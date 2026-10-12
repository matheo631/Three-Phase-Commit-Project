// Package coordinator implémente le coordinateur du Three-Phase Commit.
//
// RESPONSABLE : Personne 2
//
// Ce qui est DÉJÀ fourni : la structure, le constructeur et Run(), qui
// enchaîne les trois phases. Lis Run() en premier : il montre tout le protocole.
//
// Ce qu'il te reste à faire (cherche "TODO(P2)") :
//  1. broadcast()      : envoyer un message à tous les participants
//  2. collect()        : attendre les réponses avec un timeout
//  3. phaseCanCommit() : phase 1
//  4. phasePreCommit() : phase 2, envoi de PreCommit
//  5. waitAcks()       : phase 2, attente des ACK
//  6. phaseDoCommit()  : phase 3
package coordinator

import (
	"time"

	"threepc/logger"
	"threepc/protocol"
)

// Coordinator pilote une transaction auprès des participants.
type Coordinator struct {
	ID           protocol.NodeID   // toujours protocol.CoordinatorID
	Participants []protocol.NodeID // IDs des participants (1, 2, 3...)
	Net          protocol.Network  // réseau utilisé pour envoyer/recevoir
	Log          *logger.Logger

	// --- Options utilisées par les scénarios (Personne 4) ---

	// CrashAfterPreCommit : si true, le coordinateur "meurt" juste après
	// avoir envoyé PreCommit, sans attendre les ACK ni envoyer DoCommit.
	CrashAfterPreCommit bool

	// BeforePreCommit : fonction appelée juste avant la phase 2 (peut être nil).
	// Sert par exemple à déclencher une partition réseau au pire moment.
	BeforePreCommit func()

	// OnCrash : fonction appelée quand le coordinateur crashe (peut être nil).
	// Le scénario y appelle en général net.Crash(protocol.CoordinatorID).
	OnCrash func()
}

// New crée un coordinateur pour la liste de participants donnée.
func New(participants []protocol.NodeID, net protocol.Network, log *logger.Logger) *Coordinator {
	return &Coordinator{
		ID:           protocol.CoordinatorID,
		Participants: participants,
		Net:          net,
		Log:          log,
	}
}

// Run exécute le protocole complet pour la transaction txID
// et retourne la décision prise. (DÉJÀ FOURNI)
func (c *Coordinator) Run(txID string) protocol.Decision {
	c.Log.Event(c.ID, "début de la transaction %s", txID)

	// ---- Phase 1 : CanCommit ----
	if !c.phaseCanCommit(txID) {
		c.Log.Event(c.ID, "au moins un NON ou un silence -> ABORT")
		c.broadcast(protocol.MsgAbort, txID)
		return protocol.DecisionAbort
	}

	if c.BeforePreCommit != nil {
		c.BeforePreCommit()
	}

	// ---- Phase 2 : PreCommit ----
	c.phasePreCommit(txID)

	if c.CrashAfterPreCommit {
		// Le coordinateur meurt juste après avoir ENVOYÉ PreCommit,
		// sans attendre les ACK ni envoyer DoCommit.
		c.Log.Event(c.ID, "*** CRASH juste après l'envoi de PreCommit ***")
		if c.OnCrash != nil {
			c.OnCrash()
		}
		return protocol.DecisionNone
	}

	if !c.waitAcks(txID) {
		// Choix de simplification : s'il manque des ACK, on annule.
		c.Log.Event(c.ID, "ACK manquants -> ABORT")
		c.broadcast(protocol.MsgAbort, txID)
		return protocol.DecisionAbort
	}

	// ---- Phase 3 : DoCommit ----
	c.phaseDoCommit(txID)
	c.Log.Event(c.ID, "transaction %s VALIDÉE", txID)
	return protocol.DecisionCommit
}

// broadcast envoie un message de type t à tous les participants.
func (c *Coordinator) broadcast(t protocol.MsgType, txID string) {
	// TODO(P2) : pour chaque id de c.Participants, appeler
	//   c.Net.Send(protocol.Message{From: c.ID, To: id, Type: t, TxID: txID})
	// puis afficher une seule ligne : c.Log.Event(c.ID, "envoie %s à tous", t)
}

// collect attend les réponses des participants pendant au plus "timeout".
// Il ne garde que les messages de la transaction txID dont le type est
// dans "accepted". Il s'arrête dès qu'il a une réponse par participant.
//
// Exemple : collect("tx-1", []protocol.MsgType{protocol.MsgVoteYes, protocol.MsgVoteNo}, protocol.CoordinatorTimeout)
func (c *Coordinator) collect(txID string, accepted []protocol.MsgType, timeout time.Duration) []protocol.Message {
	// TODO(P2) : indice de structure
	//
	//   var replies []protocol.Message
	//   deadline := time.After(timeout)
	//   for len(replies) < len(c.Participants) {
	//       select {
	//       case msg := <-c.Net.Inbox(c.ID):
	//           // garder msg si msg.TxID == txID et msg.Type est dans accepted
	//           // (afficher "reçoit <type> de <P?>" avec c.Log.Event)
	//       case <-deadline:
	//           // afficher "timeout" puis retourner ce qu'on a
	//       }
	//   }
	//   return replies
	return nil
}

// phaseCanCommit : phase 1. Retourne true si TOUS les participants
// ont répondu VOTE_YES avant le timeout.
func (c *Coordinator) phaseCanCommit(txID string) bool {
	// TODO(P2) :
	//   1. c.Log.Event(c.ID, "--- Phase 1 : CanCommit ---")
	//   2. broadcast(MsgCanCommit)
	//   3. collect(VoteYes / VoteNo, CoordinatorTimeout)
	//   4. true seulement si on a len(c.Participants) réponses ET aucune n'est VoteNo
	return false
}

// phasePreCommit : phase 2, première moitié. Annonce à tous que la décision
// sera COMMIT (tout le monde a voté oui).
func (c *Coordinator) phasePreCommit(txID string) {
	// TODO(P2) :
	//   1. c.Log.Event(c.ID, "--- Phase 2 : PreCommit ---")
	//   2. broadcast(MsgPreCommit)
}

// waitAcks : phase 2, seconde moitié. Retourne true si un ACK
// a été reçu de chaque participant avant le timeout.
func (c *Coordinator) waitAcks(txID string) bool {
	// TODO(P2) :
	//   1. collect(MsgAck, CoordinatorTimeout)
	//   2. true si on a un ACK par participant
	return false
}

// phaseDoCommit : phase 3. Envoie DoCommit et attend les confirmations
// (à titre informatif : la décision est déjà prise).
func (c *Coordinator) phaseDoCommit(txID string) {
	// TODO(P2) :
	//   1. c.Log.Event(c.ID, "--- Phase 3 : DoCommit ---")
	//   2. broadcast(MsgDoCommit)
	//   3. collect(MsgHaveCommitted, CoordinatorTimeout)
}
