# Démo Three-Phase Commit (3PC) en Go

Projet CPE Lyon 4ICS - TP Recherche et Programmation Distribuée.

Simulation locale du protocole 3PC : un coordinateur et 3 participants, chacun dans une goroutine. Ils communiquent par des canaux Go via un réseau simulé capable de crasher un nœud ou de couper le réseau en deux.

La fiche synthétique est dans [`Fiche synthétique - Three-Phase Commit (3PC).md`](<Fiche synthétique - Three-Phase Commit (3PC).md>).

## Groupe

| Membre | Rôle |
| --- | --- |
| Mathéo Blachier | Squelette commun (`protocol`, `logger`, `main`), réseau simulé (`network`), fiche synthétique |
| Hugo Bertagna | Coordinateur (`coordinator`) : les 3 phases, envoi et collecte des réponses |
| François-Daniel Dao | Participant (`participant`) : machine à états et règle du timeout |
| _(prénom)_ Rouhette | Scénarios de démonstration (`scenario`) et vérification de la cohérence |

## Lancer la démo

Prérequis : Go 1.24.x (testé avec Go 1.24.13). Aucune dépendance externe : uniquement la bibliothèque standard.

```bash
go run . -list                   # liste les scénarios
go run . -scenario nominal       # lance un scénario
go run . -scenario all           # lance les 4 scénarios à la suite
go build ./... && go vet ./...   # vérifie que tout compile
go test ./...                    # vérifie le résultat des 4 scénarios
go run -race . -scenario all     # détecteur de data races
go test -race ./...
```

Sous Windows, `-race` a besoin de cgo, donc d'un compilateur C (`gcc`, par exemple MinGW-w64) dans le `PATH`. Sous Linux et macOS, il fonctionne directement.

## Les 4 scénarios

| Nom | Ce qui se passe | Résultat attendu | Ce qu'on montre |
| --- | --- | --- | --- |
| `nominal` | Tout le monde vote oui | Tous COMMITTED | Le déroulé des 3 phases |
| `vote-no` | P2 vote non | Tous ABORTED | L'atomicité : un non suffit |
| `coord-crash` | Le coordinateur crashe après PreCommit | Tous COMMITTED | **L'avantage du 3PC** : pas de blocage |
| `partition` | Réseau coupé en {COORD, P1} / {P2, P3}, puis crash | P1 COMMITTED, P2 et P3 ABORTED | **La limite du 3PC** : incohérence |

## Questions de l'exercice 2

**Quelle partie de l'algorithme avons-nous implémentée ?** Le protocole complet côté coordinateur et participants : les 3 phases (CanCommit, PreCommit, DoCommit), l'annulation, et surtout la règle de timeout des participants qui rend le 3PC non bloquant (en attente -> abort, préparé -> commit). Le réseau simulé permet d'injecter des pannes franches et des partitions. Nous n'avons pas implémenté le protocole de terminaison (élection d'un nouveau coordinateur).

**Le code permet-il de visualiser un scénario de consensus ?** Oui. Chaque message envoyé, reçu ou perdu et chaque changement d'état est affiché avec l'heure et une couleur par nœud. Un résumé final donne l'état de chaque participant et indique si la décision est cohérente :

```
[+ 0.40s] P1    | état INIT -> WAITING
[+ 0.40s] P1    | répond VOTE_YES
...
===== Résumé =====
           COORD : décision COMMIT
           => COHÉRENT : tous les participants ont pris la même décision
```

## Structure du projet

```
Three-Phase-Commit-Project/
├── go.mod                       module "threepc"
├── main.go                      ligne de commande
├── protocol/protocol.go         types, états, constantes, interface réseau
├── logger/logger.go             affichage coloré
├── network/network.go           réseau simulé, crash, partition
├── coordinator/coordinator.go   coordinateur, 3 phases
├── participant/participant.go   participant, règle du timeout
└── scenario/
    ├── scenario.go              scénarios de démo
    └── scenario_test.go         tests des 4 scénarios
```

## Qui dépend de qui

```
main ──> scenario ──> coordinator ──┐
                 ├──> participant ──┼──> protocol
                 ├──> network ──────┤
                 └──> logger ───────┘
```

Le coordinateur et les participants ne connaissent que l'interface `protocol.Network`, jamais le réseau concret.

## Organisation du travail

Un package par personne, donc pas de conflit entre les fichiers. `protocol/protocol.go` fixe les noms partagés (messages, états, constantes) dès le départ. Chacun a travaillé sur sa branche (`feat/network`, `feat/coordinator`, `feat/participant`, `feat/scenarios`), fusionnée dans `main` par pull request.

## Simplifications assumées

Le but est de comprendre le mécanisme, pas d'être exhaustif :

- une seule transaction par exécution ;
- pas de protocole de terminaison avec élection d'un nouveau coordinateur : les participants appliquent directement la règle du timeout ;
- s'il manque des ACK en phase 2, le coordinateur annule ;
- les délais sont ralentis (200 ms par message) pour que les logs soient lisibles.
