// Package participant implémente un participant du Three-Phase Commit.
//
// Un participant est une machine à états (voir protocol.State) :
//  1. onCanCommit() : voter oui ou non
//  2. onPreCommit() : passer en PREPARED et répondre ACK
//  3. onDoCommit()  : valider
//  4. onAbort()     : annuler
//  5. onTimeout()   : plus de nouvelles du coordinateur -> protocole de
//     terminaison (terminate) : le plus petit ID joignable est élu et décide
package participant

import (
	"slices"
	"strings"
	"sync"
	"threepc/logger"
	"threepc/protocol"
	"time"
)

// Participant est un nœud qui vote puis applique la décision.
type Participant struct {
	ID      protocol.NodeID
	Net     protocol.Network
	Log     *logger.Logger
	VoteYes bool              // ce que ce participant votera (true = oui), fixé par le scénario
	Peers   []protocol.NodeID // les autres participants, pour le protocole de terminaison
	mu      sync.Mutex        // protège state
	state   protocol.State    // état courant : lire avec State(), écrire avec setState()

	txID        string // transaction en cours, reçue avec CanCommit
	terminating bool   // true pendant le protocole de terminaison
}

// New crée un participant dans l'état INIT.
func New(id protocol.NodeID, net protocol.Network, log *logger.Logger, voteYes bool) *Participant {
	return &Participant{
		ID:      id,
		Net:     net,
		Log:     log,
		VoteYes: voteYes,
		state:   protocol.StateInit,
	}
}

// State retourne l'état courant (lecture thread-safe).
func (p *Participant) State() protocol.State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// setState change l'état et affiche la transition.
func (p *Participant) setState(s protocol.State) {
	p.mu.Lock()
	old := p.state
	p.state = s
	p.mu.Unlock()
	p.Log.Event(p.ID, "état %s -> %s", old, s)
}

// isFinished indique si le participant est dans un état final.
func (p *Participant) isFinished() bool {
	s := p.State()
	return s == protocol.StateCommitted || s == protocol.StateAborted
}

// send envoie un message à un autre nœud, avec notre état courant.
func (p *Participant) send(to protocol.NodeID, t protocol.MsgType, txID string) {
	p.Net.Send(protocol.Message{From: p.ID, To: to, Type: t, TxID: txID, State: p.State()})
}

// sendAll envoie un message de type t à chaque nœud de "to".
func (p *Participant) sendAll(to []protocol.NodeID, t protocol.MsgType) {
	if len(to) == 0 {
		return
	}
	var names []string
	for _, id := range to {
		names = append(names, logger.NodeName(id))
	}
	p.Log.Event(p.ID, "envoie %s à %s", t, strings.Join(names, " "))
	for _, id := range to {
		p.send(id, t, p.txID)
	}
}

// reply répond à l'expéditeur d'un message (coordinateur ou nouveau coordinateur).
func (p *Participant) reply(msg protocol.Message, t protocol.MsgType) {
	p.Log.Event(p.ID, "répond %s", t)
	p.send(msg.From, t, msg.TxID)
}

// Run est la boucle principale du participant. Elle s'arrête quand le
// participant atteint un état final (ou à SimulationDeadline).
//
// À chaque tour, trois choses peuvent arriver :
//   - un message arrive          -> handleMessage
//   - rien pendant le timeout    -> onTimeout
//   - la simulation est terminée -> on s'arrête
func (p *Participant) Run() {
	deadline := time.After(protocol.SimulationDeadline)
	for !p.isFinished() {
		select {
		case msg := <-p.Net.Inbox(p.ID):
			p.handleMessage(msg)
		case <-time.After(protocol.ParticipantTimeout):
			p.onTimeout()
		case <-deadline:
			p.Log.Event(p.ID, "fin de simulation, état final %s", p.State())
			return
		}
	}
}

// handleMessage aiguille un message vers la bonne fonction.
func (p *Participant) handleMessage(msg protocol.Message) {
	p.Log.Event(p.ID, "reçoit %s de %s", msg.Type, logger.NodeName(msg.From))
	switch msg.Type {
	case protocol.MsgCanCommit:
		p.onCanCommit(msg)
	case protocol.MsgPreCommit:
		p.onPreCommit(msg)
	case protocol.MsgDoCommit:
		p.onDoCommit(msg)
	case protocol.MsgAbort:
		p.onAbort(msg)
	case protocol.MsgStateReq:
		p.onStateReq(msg)
	}
}

// onCanCommit : phase 1, le coordinateur demande un vote.
func (p *Participant) onCanCommit(msg protocol.Message) {
	p.txID = msg.TxID
	if p.VoteYes {
		p.setState(protocol.StateWaiting)
		p.reply(msg, protocol.MsgVoteYes)
	} else {
		p.setState(protocol.StateAborted)
		p.reply(msg, protocol.MsgVoteNo)
	}
}

// onPreCommit : phase 2, tout le monde a voté oui.
// Un participant déjà PREPARED répond aussi ACK : le nouveau coordinateur
// élu pendant la terminaison renvoie PreCommit à tout le monde.
func (p *Participant) onPreCommit(msg protocol.Message) {
	if p.State() == protocol.StateWaiting {
		p.setState(protocol.StatePrepared)
	}
	if p.State() == protocol.StatePrepared {
		p.reply(msg, protocol.MsgAck)
	}
}

// onDoCommit : phase 3, validation définitive.
func (p *Participant) onDoCommit(msg protocol.Message) {
	p.setState(protocol.StateCommitted)
	p.reply(msg, protocol.MsgHaveCommitted)
}

// onAbort : le coordinateur (ou le nouveau coordinateur) annule la transaction.
func (p *Participant) onAbort(msg protocol.Message) {
	p.setState(protocol.StateAborted)
}

// onTimeout : aucune nouvelle du coordinateur depuis ParticipantTimeout.
// C'est ICI que le 3PC diffère du 2PC : les participants terminent la
// transaction sans lui.
func (p *Participant) onTimeout() {
	if p.State() == protocol.StateInit {
		// Pas encore voté : le coordinateur n'a pas pu décider COMMIT.
		p.Log.Event(p.ID, "timeout en état INIT -> décision locale ABORT")
		p.setState(protocol.StateAborted)
		return
	}
	p.Log.Event(p.ID, "timeout en état %s : le coordinateur ne répond plus", p.State())
	p.terminate()
}

// ---------------------------------------------------------------------------
// Protocole de terminaison (Skeen), version simplifiée
// ---------------------------------------------------------------------------

// onStateReq : un autre participant n'a plus de nouvelles du coordinateur et
// demande notre état. On répond, puis on lance nous aussi la terminaison.
func (p *Participant) onStateReq(msg protocol.Message) {
	p.reply(msg, protocol.MsgStateReply)
	s := p.State()
	if !p.terminating && (s == protocol.StateWaiting || s == protocol.StatePrepared) {
		p.terminate()
	}
}

// terminate termine la transaction sans le coordinateur :
//  1. on demande leur état aux autres participants ;
//  2. élection : le plus petit ID parmi ceux qui ont répondu (et nous)
//     devient le nouveau coordinateur, chacun fait le même calcul ;
//  3. le nouveau coordinateur décide avec la règle de Skeen (anyPrepared)
//     et termine la transaction comme le ferait le coordinateur.
//
// Les autres attendent sa décision. S'il tombe en panne à son tour,
// leur prochain timeout relance une élection.
func (p *Participant) terminate() {
	p.terminating = true
	defer func() { p.terminating = false }()

	// 1. On demande leur état aux autres.
	p.Log.Event(p.ID, "--- terminaison : je demande l'état des autres ---")
	p.sendAll(p.Peers, protocol.MsgStateReq)
	states := p.waitReplies(protocol.MsgStateReply, p.Peers)
	if p.isFinished() {
		return // une décision est arrivée pendant l'attente
	}
	states[p.ID] = p.State()

	// 2. Élection : le plus petit ID joignable.
	leader := p.ID
	var alive []protocol.NodeID // les autres participants joignables
	for id := range states {
		leader = min(leader, id)
		if id != p.ID {
			alive = append(alive, id)
		}
	}
	slices.Sort(alive)
	if leader != p.ID {
		p.Log.Event(p.ID, "%s est élu nouveau coordinateur, j'attends sa décision", logger.NodeName(leader))
		return
	}
	p.Log.Event(p.ID, "je suis élu nouveau coordinateur (plus petit ID joignable)")

	// 3. Décision.
	if !anyPrepared(states) {
		p.Log.Event(p.ID, "personne n'est PREPARED -> ABORT")
		p.sendAll(p.Peers, protocol.MsgAbort)
		p.setState(protocol.StateAborted)
		return
	}
	p.Log.Event(p.ID, "un participant est PREPARED -> COMMIT")
	// Comme le vrai coordinateur : PreCommit, puis DoCommit. Personne ne valide
	// tant qu'un autre est encore WAITING : si on tombe en panne entre les deux,
	// le prochain élu trouvera des PREPARED et validera lui aussi.
	if p.State() == protocol.StateWaiting {
		p.setState(protocol.StatePrepared)
	}
	p.sendAll(alive, protocol.MsgPreCommit)
	p.waitReplies(protocol.MsgAck, alive)
	if p.isFinished() {
		return
	}
	p.sendAll(p.Peers, protocol.MsgDoCommit)
	p.setState(protocol.StateCommitted)
}

// waitReplies attend un message de type t de chaque nœud de "from", au plus
// CoordinatorTimeout, et retourne l'état envoyé par chacun. Pendant l'attente,
// les autres messages sont traités normalement (demande d'état, décision...).
func (p *Participant) waitReplies(t protocol.MsgType, from []protocol.NodeID) map[protocol.NodeID]protocol.State {
	got := map[protocol.NodeID]protocol.State{}
	deadline := time.After(protocol.CoordinatorTimeout)
	for len(got) < len(from) && !p.isFinished() {
		select {
		case msg := <-p.Net.Inbox(p.ID):
			if msg.Type != t {
				p.handleMessage(msg)
				continue
			}
			p.Log.Event(p.ID, "reçoit %s de %s (%s)", msg.Type, logger.NodeName(msg.From), msg.State)
			got[msg.From] = msg.State
		case <-deadline:
			p.Log.Event(p.ID, "timeout (%d/%d réponses)", len(got), len(from))
			return got
		}
	}
	return got
}

// anyPrepared applique la règle de Skeen : si un participant est PREPARED
// (ou a déjà validé), tout le monde avait voté oui, on peut valider.
// Sinon, personne n'a pu valider : on annule.
func anyPrepared(states map[protocol.NodeID]protocol.State) bool {
	for _, s := range states {
		if s == protocol.StatePrepared || s == protocol.StateCommitted {
			return true
		}
	}
	return false
}
