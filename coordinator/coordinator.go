// Package coordinator implémente le coordinateur du Three-Phase Commit.
package coordinator

import (
	"time"

	"threepc/logger"
	"threepc/protocol"
)

// Coordinator pilote une transaction auprès des participants.
type Coordinator struct {
	ID           protocol.NodeID
	Participants []protocol.NodeID
	Net          protocol.Network
	Log          *logger.Logger

	// CrashAfterPreCommit : le coordinateur meurt juste après avoir envoyé PreCommit.
	CrashAfterPreCommit bool

	// BeforePreCommit : appelée juste avant la phase 2 (peut être nil).
	BeforePreCommit func()

	// OnCrash : appelée quand le coordinateur crashe (peut être nil).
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
// et retourne la décision prise.
func (c *Coordinator) Run(txID string) protocol.Decision {
	c.Log.Event(c.ID, "début de la transaction %s", txID)

	if !c.phaseCanCommit(txID) {
		c.Log.Event(c.ID, "au moins un NON ou un silence -> ABORT")
		c.broadcast(protocol.MsgAbort, txID)
		return protocol.DecisionAbort
	}

	if c.BeforePreCommit != nil {
		c.BeforePreCommit()
	}

	c.phasePreCommit(txID)

	if c.CrashAfterPreCommit {
		c.Log.Event(c.ID, "*** CRASH juste après l'envoi de PreCommit ***")
		if c.OnCrash != nil {
			c.OnCrash()
		}
		return protocol.DecisionNone
	}

	if !c.waitAcks(txID) {
		c.Log.Event(c.ID, "ACK manquants -> ABORT")
		c.broadcast(protocol.MsgAbort, txID)
		return protocol.DecisionAbort
	}

	c.phaseDoCommit(txID)
	c.Log.Event(c.ID, "transaction %s VALIDÉE", txID)
	return protocol.DecisionCommit
}

// broadcast envoie un message de type t à tous les participants.
func (c *Coordinator) broadcast(t protocol.MsgType, txID string) {
	for _, id := range c.Participants {
		c.Net.Send(protocol.Message{From: c.ID, To: id, Type: t, TxID: txID})
	}
	c.Log.Event(c.ID, "envoie %s à tous", t)
}

// collect attend les réponses de type "accepted" pour txID, au plus "timeout".
// Il s'arrête dès qu'il a une réponse par participant.
func (c *Coordinator) collect(txID string, accepted []protocol.MsgType, timeout time.Duration) []protocol.Message {
	var replies []protocol.Message
	deadline := time.After(timeout)
	for len(replies) < len(c.Participants) {
		select {
		case msg := <-c.Net.Inbox(c.ID):
			if msg.TxID != txID || !contains(accepted, msg.Type) {
				continue
			}
			c.Log.Event(c.ID, "reçoit %s de %s", msg.Type, logger.NodeName(msg.From))
			replies = append(replies, msg)
		case <-deadline:
			c.Log.Event(c.ID, "timeout (%d/%d réponses)", len(replies), len(c.Participants))
			return replies
		}
	}
	return replies
}

func contains(l []protocol.MsgType, t protocol.MsgType) bool {
	for _, x := range l {
		if x == t {
			return true
		}
	}
	return false
}

// phaseCanCommit : phase 1. true si TOUS les participants votent oui avant le timeout.
func (c *Coordinator) phaseCanCommit(txID string) bool {
	c.Log.Event(c.ID, "--- Phase 1 : CanCommit ---")
	c.broadcast(protocol.MsgCanCommit, txID)
	replies := c.collect(txID,
		[]protocol.MsgType{protocol.MsgVoteYes, protocol.MsgVoteNo},
		protocol.CoordinatorTimeout)
	if len(replies) < len(c.Participants) {
		return false
	}
	for _, r := range replies {
		if r.Type == protocol.MsgVoteNo {
			return false
		}
	}
	return true
}

// phasePreCommit : phase 2, annonce à tous que la décision sera COMMIT.
func (c *Coordinator) phasePreCommit(txID string) {
	c.Log.Event(c.ID, "--- Phase 2 : PreCommit ---")
	c.broadcast(protocol.MsgPreCommit, txID)
}

// waitAcks : phase 2, true si un ACK a été reçu de chaque participant.
func (c *Coordinator) waitAcks(txID string) bool {
	replies := c.collect(txID, []protocol.MsgType{protocol.MsgAck}, protocol.CoordinatorTimeout)
	return len(replies) == len(c.Participants)
}

// phaseDoCommit : phase 3, validation définitive (confirmations informatives).
func (c *Coordinator) phaseDoCommit(txID string) {
	c.Log.Event(c.ID, "--- Phase 3 : DoCommit ---")
	c.broadcast(protocol.MsgDoCommit, txID)
	c.collect(txID, []protocol.MsgType{protocol.MsgHaveCommitted}, protocol.CoordinatorTimeout)
}
