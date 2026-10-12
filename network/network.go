// Package network simule le réseau entre les nœuds avec des canaux Go.
//
// RESPONSABLE : Personne 1
//
// Ce qui est DÉJÀ fourni : la livraison de base des messages (avec latence).
// Les autres membres peuvent donc tester leur code avant que ta partie soit finie.
//
// Partie complétée :
//  1. Crash()      : marquer un nœud comme mort
//  2. Partition()  : couper le réseau en plusieurs groupes
//  3. Heal()       : réparer le réseau
//  4. canDeliver() : décider si un message passe ou est perdu
package network

import (
	"strings"
	"sync"
	"time"

	"threepc/logger"
	"threepc/protocol"
)

// inboxSize est la taille du tampon de chaque boîte de réception.
// Assez grand pour qu'un envoi ne bloque jamais dans nos scénarios.
const inboxSize = 100

// SimNetwork est le réseau simulé. Il implémente protocol.Network.
type SimNetwork struct {
	mu sync.Mutex // protège crashed et partition

	// inboxes : une boîte de réception par nœud (créées une seule fois dans New).
	inboxes map[protocol.NodeID]chan protocol.Message

	// crashed : nœuds en panne. Un nœud en panne n'envoie et ne reçoit plus rien.
	crashed map[protocol.NodeID]bool

	// partition : numéro de groupe de chaque nœud.
	// Map vide = pas de partition, tout le monde se parle.
	// Deux nœuds ne se parlent que s'ils ont le même numéro de groupe.
	partition map[protocol.NodeID]int

	log *logger.Logger
}

// New crée un réseau pour les nœuds donnés (coordinateur compris).
func New(ids []protocol.NodeID, log *logger.Logger) *SimNetwork {
	n := &SimNetwork{
		inboxes:   make(map[protocol.NodeID]chan protocol.Message),
		crashed:   make(map[protocol.NodeID]bool),
		partition: make(map[protocol.NodeID]int),
		log:       log,
	}
	for _, id := range ids {
		n.inboxes[id] = make(chan protocol.Message, inboxSize)
	}
	return n
}

// Send envoie un message de façon asynchrone, après protocol.NetworkDelay.
// Si canDeliver refuse le message, il est perdu (et on l'affiche).
func (n *SimNetwork) Send(msg protocol.Message) {
	inbox, ok := n.inboxes[msg.To]
	if !ok {
		return // destinataire inconnu : on ignore
	}
	// La vérification se fait AU DÉPART : un message envoyé juste avant
	// un crash arrive quand même (c'est le comportement d'une panne franche).
	if !n.canDeliver(msg.From, msg.To) {
		n.log.Event(msg.From, "  x message %s vers %s PERDU",
			msg.Type, logger.NodeName(msg.To))
		return
	}
	go func() {
		time.Sleep(protocol.NetworkDelay)
		inbox <- msg
	}()
}

// Inbox retourne le canal de réception d'un nœud.
func (n *SimNetwork) Inbox(id protocol.NodeID) <-chan protocol.Message {
	return n.inboxes[id]
}

// Crash simule la panne franche d'un nœud : à partir de maintenant,
// tous les messages qu'il envoie ou qu'on lui envoie sont perdus.
func (n *SimNetwork) Crash(id protocol.NodeID) {
	n.mu.Lock()
	defer n.mu.Unlock() // libère le verrou automatiquement en fin de fonction

	// Le nœud est marqué comme mort : canDeliver refusera désormais
	// tout message qu'il envoie ou qui lui est destiné.
	n.crashed[id] = true
	n.log.Event(id, "*** CRASH ***")
}

// Partition coupe le réseau en groupes isolés.
// Exemple : Partition([]NodeID{0, 1}, []NodeID{2, 3})
// => 0 et 1 se parlent, 2 et 3 se parlent, mais les deux groupes non.
func (n *SimNetwork) Partition(groups ...[]protocol.NodeID) {
	n.mu.Lock()
	defer n.mu.Unlock()

	// On repart d'une map vide pour effacer une éventuelle partition précédente.
	n.partition = make(map[protocol.NodeID]int)

	// Chaque nœud reçoit le numéro de son groupe (0, 1, 2...).
	// Deux nœuds avec le même numéro pourront se parler, les autres non.
	for numGroupe, groupe := range groups {
		for _, id := range groupe {
			n.partition[id] = numGroupe
		}
	}

	// Affichage lisible, ex. : "PARTITION : [COORD P1] | [P2 P3]"
	affichage := ""
	for i, groupe := range groups {
		if i > 0 {
			affichage += " | "
		}
		noms := []string{}
		for _, id := range groupe {
			noms = append(noms, logger.NodeName(id))
		}
		affichage += "[" + strings.Join(noms, " ") + "]"
	}
	n.log.Info("*** PARTITION RÉSEAU : %s ***", affichage)
}

// Heal supprime la partition : tout le monde peut de nouveau communiquer.
// (Les nœuds crashés restent crashés.)
func (n *SimNetwork) Heal() {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Une map vide signifie "pas de partition" : tout le monde se reparle.
	// On ne touche pas à n.crashed : un nœud crashé reste crashé.
	n.partition = make(map[protocol.NodeID]int)
	n.log.Info("*** réseau réparé ***")
}

// canDeliver indique si un message de "from" vers "to" peut passer.
// Règles :
//   - si from OU to est crashé            -> false
//   - si une partition est active et que from et to
//     ne sont pas dans le même groupe      -> false
//   - sinon                                -> true
func (n *SimNetwork) canDeliver(from, to protocol.NodeID) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Règle 1 : un nœud crashé n'envoie ni ne reçoit plus rien.
	// (Une clé absente de la map vaut false : un nœud jamais crashé est vivant.)
	if n.crashed[from] || n.crashed[to] {
		return false
	}

	// Règle 2 : si une partition est active, les deux nœuds
	// doivent être dans le même groupe.
	if len(n.partition) > 0 {
		groupeFrom, okFrom := n.partition[from]
		groupeTo, okTo := n.partition[to]
		// Un nœud absent de tous les groupes est considéré comme isolé.
		if !okFrom || !okTo || groupeFrom != groupeTo {
			return false
		}
	}

	// Règle 3 : dans tous les autres cas, le message passe.
	return true
}