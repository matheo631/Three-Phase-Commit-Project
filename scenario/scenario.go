// Package scenario contient les scénarios de démonstration.
//
// RESPONSABLE : Personne 4
//
// Ce qui est DÉJÀ fourni :
//   - setup() et execute() : créent les nœuds, lancent la simulation, attendent la fin
//   - printSummary()       : affiche l'état final de chaque nœud
//   - le scénario "nominal" complet, à utiliser comme MODÈLE pour les autres
//
// Ce qu'il te reste à faire (cherche "TODO(P4)") :
//  1. checkConsistency()     : vérifier que tous les participants ont décidé pareil
//  2. runVoteNo()            : un participant vote non
//  3. runCoordinatorCrash()  : le coordinateur crashe après PreCommit
//  4. runPartition()         : partition réseau -> incohérence (limite du 3PC)
package scenario

import (
	"sync"

	"threepc/coordinator"
	"threepc/logger"
	"threepc/network"
	"threepc/participant"
	"threepc/protocol"
)

// Scenario décrit une démo lançable depuis la ligne de commande.
type Scenario struct {
	Name        string // nom passé à -scenario
	Description string // phrase affichée par -list
	Run         func()
}

// All retourne la liste des scénarios disponibles (dans l'ordre de la démo).
func All() []Scenario {
	return []Scenario{
		{"nominal", "tout le monde vote oui, la transaction est validée", runNominal},
		{"vote-no", "un participant vote non, tout le monde annule", runVoteNo},
		{"coord-crash", "le coordinateur crashe après PreCommit, les participants terminent seuls", runCoordinatorCrash},
		{"partition", "partition réseau pendant PreCommit : incohérence (limite du 3PC)", runPartition},
	}
}

// Find cherche un scénario par son nom.
func Find(name string) (Scenario, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Scenario{}, false
}

// ---------------------------------------------------------------------------
// Outils communs aux scénarios (DÉJÀ FOURNIS)
// ---------------------------------------------------------------------------

// cluster regroupe tous les objets d'une simulation.
type cluster struct {
	log   *logger.Logger
	net   *network.SimNetwork
	coord *coordinator.Coordinator
	parts []*participant.Participant
}

// setup crée un coordinateur et un participant par vote.
// Exemple : setup([]bool{true, true, false}) => P1 et P2 votent oui, P3 vote non.
func setup(votes []bool) *cluster {
	log := logger.New()

	ids := []protocol.NodeID{protocol.CoordinatorID}
	var partIDs []protocol.NodeID
	for i := range votes {
		id := protocol.NodeID(i + 1)
		ids = append(ids, id)
		partIDs = append(partIDs, id)
	}

	net := network.New(ids, log)
	cl := &cluster{
		log:   log,
		net:   net,
		coord: coordinator.New(partIDs, net, log),
	}
	for i, id := range partIDs {
		cl.parts = append(cl.parts, participant.New(id, net, log, votes[i]))
	}
	return cl
}

// execute lance les participants (une goroutine chacun), puis le coordinateur,
// et attend que tous les participants aient terminé.
func (cl *cluster) execute(txID string) protocol.Decision {
	var wg sync.WaitGroup
	for _, p := range cl.parts {
		wg.Add(1)
		go func(p *participant.Participant) {
			defer wg.Done()
			p.Run()
		}(p)
	}
	decision := cl.coord.Run(txID)
	wg.Wait()
	return decision
}

// printSummary affiche la décision du coordinateur et l'état final de chacun.
func (cl *cluster) printSummary(decision protocol.Decision) {
	cl.log.Title("Résumé")
	cl.log.Info("COORD : décision %s", decision)
	for _, p := range cl.parts {
		cl.log.Info("%-5s : %s", logger.NodeName(p.ID), p.State())
	}
	if checkConsistency(cl.parts) {
		cl.log.Info("=> COHÉRENT : tous les participants ont pris la même décision")
	} else {
		cl.log.Info("=> INCOHÉRENT : les participants ne sont pas d'accord !")
	}
}

// ---------------------------------------------------------------------------
// À compléter
// ---------------------------------------------------------------------------

// checkConsistency retourne true si tous les participants sont dans le même état.
func checkConsistency(parts []*participant.Participant) bool {
	// TODO(P4) : comparer parts[i].State() à parts[0].State() pour chaque i.
	return true
}

// runNominal : tout le monde vote oui. (DÉJÀ FOURNI - MODÈLE À COPIER)
func runNominal() {
	cl := setup([]bool{true, true, true})
	cl.log.Title("Scénario nominal : 3 participants votent OUI")
	decision := cl.execute("tx-1")
	cl.printSummary(decision)
}

// runVoteNo : P2 vote non.
// Attendu : le coordinateur envoie ABORT, tout le monde finit ABORTED.
func runVoteNo() {
	// TODO(P4) : copier runNominal avec les votes {true, false, true}.
}

// runCoordinatorCrash : le coordinateur crashe après la phase 2.
// Attendu : les participants, en PREPARED, valident seuls sur timeout.
// C'est l'AVANTAGE du 3PC sur le 2PC (en 2PC ils resteraient bloqués).
func runCoordinatorCrash() {
	// TODO(P4) :
	//   cl := setup(...)
	//   cl.coord.CrashAfterPreCommit = true
	//   cl.coord.OnCrash = func() { cl.net.Crash(protocol.CoordinatorID) }
	//   puis titre, execute, printSummary
}

// runPartition : le réseau se coupe juste avant la phase 2,
// puis le coordinateur crashe.
// Groupes : {COORD, P1} et {P2, P3}.
// Attendu : P1 reçoit PreCommit -> COMMIT sur timeout,
//
//	P2 et P3 ne le reçoivent pas -> ABORT sur timeout => INCOHÉRENT.
//
// C'est la LIMITE du 3PC.
func runPartition() {
	// TODO(P4) :
	//   cl := setup(...)
	//   cl.coord.BeforePreCommit = func() {
	//       cl.net.Partition([]protocol.NodeID{0, 1}, []protocol.NodeID{2, 3})
	//   }
	//   cl.coord.CrashAfterPreCommit = true
	//   cl.coord.OnCrash = ...
	//   puis titre, execute, printSummary
	//
	// Le PreCommit envoyé à P2 et P3 est perdu par la partition.
	// P1 est PREPARED, P2 et P3 sont restés WAITING : leurs timeouts
	// prennent des décisions opposées. À expliquer à l'oral !
}
