// Tests des 5 scénarios : on vérifie la décision du coordinateur
// et l'état final de chaque participant.
//
//	go test ./...
//	go test -race ./...
package scenario

import (
	"testing"

	"threepc/protocol"
)

// expectStates vérifie l'état final de P1, P2, P3... dans l'ordre.
func expectStates(t *testing.T, cl *cluster, want ...protocol.State) {
	t.Helper()
	for i, p := range cl.parts {
		if got := p.State(); got != want[i] {
			t.Errorf("P%d : état %s, attendu %s", p.ID, got, want[i])
		}
	}
}

// expectDecision vérifie la décision retournée par le coordinateur.
func expectDecision(t *testing.T, got, want protocol.Decision) {
	t.Helper()
	if got != want {
		t.Errorf("décision du coordinateur %s, attendu %s", got, want)
	}
}

func TestNominal(t *testing.T) {
	cl := setup([]bool{true, true, true})
	expectDecision(t, cl.execute("tx-1"), protocol.DecisionCommit)
	expectStates(t, cl, protocol.StateCommitted, protocol.StateCommitted, protocol.StateCommitted)
}

func TestVoteNo(t *testing.T) {
	cl := setup([]bool{true, false, true})
	expectDecision(t, cl.execute("tx-2"), protocol.DecisionAbort)
	expectStates(t, cl, protocol.StateAborted, protocol.StateAborted, protocol.StateAborted)
}

func TestCoordinatorCrash(t *testing.T) {
	cl := setup([]bool{true, true, true})
	cl.coord.CrashAfterPreCommit = true
	cl.coord.OnCrash = func() { cl.net.Crash(protocol.CoordinatorID) }
	expectDecision(t, cl.execute("tx-3"), protocol.DecisionNone)
	// Avantage du 3PC : sans coordinateur, les participants terminent seuls.
	expectStates(t, cl, protocol.StateCommitted, protocol.StateCommitted, protocol.StateCommitted)
}

func TestCrashMid(t *testing.T) {
	cl := setup([]bool{true, true, true})
	cl.coord.BeforePreCommit = func() {
		cl.net.Partition([]protocol.NodeID{0, 1}, []protocol.NodeID{2, 3})
	}
	cl.coord.CrashAfterPreCommit = true
	cl.coord.OnCrash = func() {
		cl.net.Crash(protocol.CoordinatorID)
		cl.net.Heal()
	}
	expectDecision(t, cl.execute("tx-5"), protocol.DecisionNone)
	// Seul P1 a reçu PreCommit : la terminaison élit P1, qui fait valider tout le monde.
	expectStates(t, cl, protocol.StateCommitted, protocol.StateCommitted, protocol.StateCommitted)
}

func TestPartition(t *testing.T) {
	cl := setup([]bool{true, true, true})
	cl.coord.BeforePreCommit = func() {
		cl.net.Partition([]protocol.NodeID{0, 1}, []protocol.NodeID{2, 3})
	}
	cl.coord.CrashAfterPreCommit = true
	cl.coord.OnCrash = func() { cl.net.Crash(protocol.CoordinatorID) }
	expectDecision(t, cl.execute("tx-4"), protocol.DecisionNone)
	// Limite du 3PC : P1 valide, P2 et P3 annulent.
	expectStates(t, cl, protocol.StateCommitted, protocol.StateAborted, protocol.StateAborted)
	if checkConsistency(cl.parts) {
		t.Error("checkConsistency devrait détecter l'incohérence")
	}
}
