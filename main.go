// Démonstration du Three-Phase Commit (3PC) - CPE Lyon 4ICS.
//
// Utilisation :
//
//	go run . -list                    liste les scénarios
//	go run . -scenario nominal        lance un scénario
//	go run . -scenario all            lance tous les scénarios à la suite
//
// Fichier COMMUN, déjà complet.
package main

import (
	"flag"
	"fmt"
	"os"

	"threepc/scenario"
)

func main() {
	name := flag.String("scenario", "nominal", "nom du scénario à lancer (ou \"all\")")
	list := flag.Bool("list", false, "affiche la liste des scénarios")
	flag.Parse()

	if *list {
		fmt.Println("Scénarios disponibles :")
		for _, s := range scenario.All() {
			fmt.Printf("  %-12s %s\n", s.Name, s.Description)
		}
		return
	}

	if *name == "all" {
		for _, s := range scenario.All() {
			s.Run()
		}
		return
	}

	s, ok := scenario.Find(*name)
	if !ok {
		fmt.Printf("scénario inconnu : %q (utilisez -list)\n", *name)
		os.Exit(1)
	}
	s.Run()
}
