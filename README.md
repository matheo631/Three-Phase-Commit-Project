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
| Menehould Rouhette | Scénarios de démonstration (`scenario`) et vérification de la cohérence |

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

## Réponses aux questions

### Exercice 1 - Recherche théorique

**Q1. Quelle garantie de cohérence (forte, éventuelle, causale) est assurée par votre algorithme ?**

Forte. Tous les nœuds appliquent la même décision, et une transaction validée l'est partout (atomicité). Cette garantie ne tient que si les hypothèses sont respectées, notamment l'absence de partition.

**Q2. Quelle hypothèse de synchronisation (synchrone, partiellement synchrone, asynchrone) fait l'algorithme ?**

Synchrone. Les délais de messages sont supposés bornés, ce qui rend les timeouts fiables pour détecter une panne. Sur un réseau asynchrone, un message simplement lent est pris pour une panne, et la règle de timeout peut alors produire des décisions contradictoires. C'est la raison pour laquelle Paxos ou Raft visent plutôt le modèle partiellement synchrone.

### Exercice 2 - Démonstration en Go

**Q1. Quelle partie de votre algorithme avez-vous choisi d'implémenter ?**

Le protocole complet côté coordinateur et participants : les 3 phases (CanCommit, PreCommit, DoCommit), l'annulation, et surtout la règle de timeout des participants qui rend le 3PC non bloquant (en attente -> abort, préparé -> commit). Le réseau simulé permet d'injecter des pannes franches et des partitions. Nous n'avons pas implémenté le protocole de terminaison (élection d'un nouveau coordinateur).

**Q2. Votre code permet-il de visualiser un scénario de consensus ?**

Oui. Chaque message envoyé, reçu ou perdu et chaque changement d'état est affiché avec l'heure et une couleur par nœud. Un résumé final donne l'état de chaque participant et indique si la décision est cohérente. Les 4 scénarios montrent le déroulé normal, l'annulation sur un vote non, l'avantage du 3PC (crash du coordinateur sans blocage) et sa limite (incohérence en cas de partition).

Extrait de la sortie :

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
