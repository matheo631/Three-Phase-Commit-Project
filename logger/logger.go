// Package logger affiche les événements de la simulation de façon lisible :
// horodatage relatif, nom du nœud et une couleur par nœud.
//
// Fichier COMMUN, déjà complet : il n'y a rien à modifier ici.
package logger

import (
	"fmt"
	"sync"
	"time"

	"threepc/protocol"
)

// Codes couleur ANSI (une couleur par nœud).
var colors = []string{
	"\033[1;35m", // coordinateur : violet
	"\033[1;32m", // P1 : vert
	"\033[1;34m", // P2 : bleu
	"\033[1;33m", // P3 : jaune
	"\033[1;36m", // P4 : cyan
}

const reset = "\033[0m"

// Logger écrit les événements dans le terminal.
// Il est utilisable sans risque depuis plusieurs goroutines.
type Logger struct {
	mu    sync.Mutex
	start time.Time
}

// New crée un logger dont l'horloge démarre maintenant.
func New() *Logger {
	return &Logger{start: time.Now()}
}

// NodeName retourne le nom affiché d'un nœud : "COORD", "P1", "P2", ...
func NodeName(id protocol.NodeID) string {
	if id == protocol.CoordinatorID {
		return "COORD"
	}
	return fmt.Sprintf("P%d", id)
}

// Event affiche un événement concernant un nœud.
//
//	log.Event(p.ID, "vote %s", protocol.MsgVoteYes)
//	=> [+ 0.40s] P1    | vote VOTE_YES
func (l *Logger) Event(id protocol.NodeID, format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	color := colors[int(id)%len(colors)]
	elapsed := time.Since(l.start).Seconds()
	fmt.Printf("[+%5.2fs] %s%-5s%s | %s\n",
		elapsed, color, NodeName(id), reset, fmt.Sprintf(format, args...))
}

// Title affiche un titre de section (début de scénario, résumé...).
func (l *Logger) Title(text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Printf("\n\033[1m===== %s =====\033[0m\n", text)
}

// Info affiche une ligne neutre, sans nœud associé.
func (l *Logger) Info(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Printf("           %s\n", fmt.Sprintf(format, args...))
}
