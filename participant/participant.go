// Package participant implémente un participant du Three-Phase Commit.
//
// RESPONSABLE : Personne 3
//
// Ce qui est DÉJÀ fourni : la structure, la boucle Run(), l'aiguillage des
// messages (handleMessage) et la gestion thread-safe de l'état.
//
// Ce qu'il te reste à faire (cherche "TODO(P3)") :
//  1. onCanCommit() : voter
//  2. onPreCommit() : passer en PREPARED et répondre ACK
//  3. onDoCommit()  : valider
//  4. onAbort()     : annuler
//  5. onTimeout()   : LA règle clé du 3PC (c'est elle qu'on montre à l'oral)
package participant

import (
	"sync"
	"time"

	"threepc/logger"
	"threepc/protocol"
)

// Participant est un nœud qui vote puis applique la décision.
type Participant struct {
	ID      protocol.NodeID
	Net     protocol.Network
	Log     *logger.Logger
	VoteYes bool // ce que ce participant votera (true = oui), fixé par le scénario

	mu    sync.Mutex     // protège state
	state protocol.State // état courant : lire avec State(), écrire avec setState()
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

// State retourne l'état courant (lecture thread-safe). (DÉJÀ FOURNI)
func (p *Participant) State() protocol.State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// setState change l'état et affiche la transition. (DÉJÀ FOURNI)
func (p *Participant) setState(s protocol.State) {
	p.mu.Lock()
	old := p.state
	p.state = s
	p.mu.Unlock()
	p.Log.Event(p.ID, "état %s -> %s", old, s)
}

// isFinished indique si le participant est dans un état final. (DÉJÀ FOURNI)
func (p *Participant) isFinished() bool {
	s := p.State()
	return s == protocol.StateCommitted || s == protocol.StateAborted
}

// reply envoie un message au coordinateur. (DÉJÀ FOURNI)
func (p *Participant) reply(t protocol.MsgType, txID string) {
	p.Log.Event(p.ID, "répond %s", t)
	p.Net.Send(protocol.Message{From: p.ID, To: protocol.CoordinatorID, Type: t, TxID: txID})
}

// Run est la boucle principale du participant. Elle s'arrête quand le
// participant atteint un état final (ou à SimulationDeadline). (DÉJÀ FOURNI)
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

// handleMessage aiguille un message vers la bonne fonction. (DÉJÀ FOURNI)
func (p *Participant) handleMessage(msg protocol.Message) {
	p.Log.Event(p.ID, "reçoit %s", msg.Type)
	switch msg.Type {
	case protocol.MsgCanCommit:
		p.onCanCommit(msg)
	case protocol.MsgPreCommit:
		p.onPreCommit(msg)
	case protocol.MsgDoCommit:
		p.onDoCommit(msg)
	case protocol.MsgAbort:
		p.onAbort(msg)
	}
}

// onCanCommit : phase 1, le coordinateur demande un vote.
func (p *Participant) onCanCommit(msg protocol.Message) {
	// TODO(P3) :
	//   - si p.VoteYes : setState(StateWaiting) puis reply(MsgVoteYes, msg.TxID)
	//   - sinon        : setState(StateAborted) puis reply(MsgVoteNo, msg.TxID)
	//     (un participant qui vote non peut annuler tout de suite)
}

// onPreCommit : phase 2, tout le monde a voté oui.
func (p *Participant) onPreCommit(msg protocol.Message) {
	// TODO(P3) :
	//   - n'agir que si l'état est StateWaiting
	//   - setState(StatePrepared) puis reply(MsgAck, msg.TxID)
}

// onDoCommit : phase 3, validation définitive.
func (p *Participant) onDoCommit(msg protocol.Message) {
	// TODO(P3) :
	//   - setState(StateCommitted) puis reply(MsgHaveCommitted, msg.TxID)
}

// onAbort : le coordinateur annule la transaction.
func (p *Participant) onAbort(msg protocol.Message) {
	// TODO(P3) :
	//   - setState(StateAborted)
}

// onTimeout : aucune nouvelle du coordinateur depuis ParticipantTimeout.
// C'est ICI que le 3PC diffère du 2PC : le participant décide SEUL.
func (p *Participant) onTimeout() {
	// TODO(P3) : appliquer la règle selon p.State()
	//
	//   StateInit     -> ABORT  (rien n'a commencé)
	//   StateWaiting  -> ABORT  (personne n'a reçu PreCommit, donc personne n'a validé)
	//   StatePrepared -> COMMIT (tout le monde a voté oui)
	//
	// Afficher la raison, par exemple :
	//   p.Log.Event(p.ID, "timeout en état %s -> décision locale %s", ...)
}
