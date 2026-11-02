// Package protocol contient TOUT ce qui est partagé entre les membres du groupe :
// identifiants des nœuds, types de messages, états, décisions, constantes de
// temps et interface réseau.
//
// !! FICHIER FIGÉ !!
// On ne le modifie qu'après accord de tout le groupe : chaque package en dépend.
package protocol

import "time"

// ---------------------------------------------------------------------------
// Identifiants des nœuds
// ---------------------------------------------------------------------------

// NodeID identifie un nœud. Le coordinateur a toujours l'ID 0,
// les participants ont les ID 1, 2, 3, ...
type NodeID int

// CoordinatorID est l'identifiant réservé au coordinateur.
const CoordinatorID NodeID = 0

// ---------------------------------------------------------------------------
// Messages échangés
// ---------------------------------------------------------------------------

// MsgType est le type d'un message du protocole 3PC.
type MsgType string

const (
	// Phase 1 - CanCommit
	MsgCanCommit MsgType = "CAN_COMMIT" // coordinateur -> participants : "peux-tu valider ?"
	MsgVoteYes   MsgType = "VOTE_YES"   // participant -> coordinateur : "oui"
	MsgVoteNo    MsgType = "VOTE_NO"    // participant -> coordinateur : "non"

	// Phase 2 - PreCommit
	MsgPreCommit MsgType = "PRE_COMMIT" // coordinateur -> participants : "tout le monde a dit oui"
	MsgAck       MsgType = "ACK"        // participant -> coordinateur : "bien reçu, je suis préparé"

	// Phase 3 - DoCommit
	MsgDoCommit      MsgType = "DO_COMMIT"      // coordinateur -> participants : "validez"
	MsgHaveCommitted MsgType = "HAVE_COMMITTED" // participant -> coordinateur : "c'est validé"

	// Annulation (possible pendant les phases 1 et 2)
	MsgAbort MsgType = "ABORT" // coordinateur -> participants : "annulez"

	// Protocole de terminaison (entre participants, quand le coordinateur ne répond plus)
	MsgStateReq   MsgType = "STATE_REQ"   // participant -> participants : "dans quel état es-tu ?"
	MsgStateReply MsgType = "STATE_REPLY" // participant -> participant : "voici mon état" (champ State)
)

// Message est l'unique structure qui circule sur le réseau simulé.
type Message struct {
	From  NodeID  // expéditeur
	To    NodeID  // destinataire
	Type  MsgType // type du message (voir constantes ci-dessus)
	TxID  string  // identifiant de la transaction, ex. "tx-1"
	State State   // état de l'expéditeur (utile pour STATE_REPLY)
}

// ---------------------------------------------------------------------------
// États d'un participant
// ---------------------------------------------------------------------------

// State est l'état courant d'un participant (machine à états du 3PC).
//
//	INIT --(vote oui)--> WAITING --(PreCommit)--> PREPARED --(DoCommit)--> COMMITTED
//	  |                     |
//	  +--(vote non)---------+--(Abort)--> ABORTED
//
// Si le coordinateur ne répond plus (timeout) :
//   - INIT : ABORTED, le participant n'a pas voté donc personne n'a pu valider ;
//   - WAITING ou PREPARED : protocole de terminaison, le plus petit ID
//     joignable devient le nouveau coordinateur et décide pour tous.
type State string

const (
	StateInit      State = "INIT"      // n'a pas encore voté
	StateWaiting   State = "WAITING"   // a voté oui, attend PreCommit
	StatePrepared  State = "PREPARED"  // a reçu PreCommit, attend DoCommit
	StateCommitted State = "COMMITTED" // état final : transaction validée
	StateAborted   State = "ABORTED"   // état final : transaction annulée
)

// ---------------------------------------------------------------------------
// Décision du coordinateur
// ---------------------------------------------------------------------------

// Decision est ce que retourne le coordinateur à la fin de son exécution.
type Decision string

const (
	DecisionCommit Decision = "COMMIT"
	DecisionAbort  Decision = "ABORT"
	DecisionNone   Decision = "NONE" // le coordinateur a crashé avant de décider
)

// ---------------------------------------------------------------------------
// Constantes de temps (ralenties exprès pour que la démo soit lisible)
// ---------------------------------------------------------------------------

const (
	NetworkDelay       = 200 * time.Millisecond // latence simulée d'un message
	CoordinatorTimeout = 1 * time.Second        // attente max des réponses par le coordinateur
	ParticipantTimeout = 2 * time.Second        // silence max toléré par un participant
	SimulationDeadline = 10 * time.Second       // sécurité : fin forcée de la simulation
)

// ---------------------------------------------------------------------------
// Interface réseau
// ---------------------------------------------------------------------------

// Network est le contrat entre le réseau (Personne 1) et les nœuds
// (Personnes 2 et 3). Les nœuds ne connaissent QUE cette interface.
type Network interface {
	// Send envoie un message de façon asynchrone (ne bloque jamais).
	Send(msg Message)
	// Inbox retourne le canal de réception d'un nœud.
	Inbox(id NodeID) <-chan Message
}
