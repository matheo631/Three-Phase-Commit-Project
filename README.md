# Démo Three-Phase Commit (3PC) en Go

Projet CPE Lyon 4ICS - TP Recherche et Programmation Distribuée.

Simulation locale du protocole 3PC : un coordinateur et 3 participants, chacun dans une goroutine. Ils communiquent par des canaux Go via un réseau simulé capable de crasher un nœud ou de couper le réseau en deux.

## Lancer la démo

Prérequis : Go 1.22 ou plus récent. Aucune dépendance externe : uniquement la bibliothèque standard.

```bash
go run . -list                   # liste les scénarios
go run . -scenario nominal       # lance un scénario
go run . -scenario all           # lance les 4 scénarios à la suite
go build ./... && go vet ./...   # vérifie que tout compile
```

## Les 4 scénarios

| Nom | Ce qui se passe | Résultat attendu | Ce qu'on montre |
| --- | --- | --- | --- |
| `nominal` | Tout le monde vote oui | Tous COMMITTED | Le déroulé des 3 phases |
| `vote-no` | P2 vote non | Tous ABORTED | L'atomicité : un non suffit |
| `coord-crash` | Le coordinateur crashe après PreCommit | Tous COMMITTED | **L'avantage du 3PC** : pas de blocage |
| `partition` | Réseau coupé en {COORD, P1} / {P2, P3}, puis crash | P1 COMMITTED, P2 et P3 ABORTED | **La limite du 3PC** : incohérence |

## Structure du projet

```
3pc-demo/
├── go.mod                    module "threepc"
├── main.go                   COMMUN  - ligne de commande (complet)
├── protocol/protocol.go      COMMUN  - types, états, constantes (FIGÉ)
├── logger/logger.go          COMMUN  - affichage coloré (complet)
├── network/network.go        Personne 1 - réseau simulé, crash, partition
├── coordinator/coordinator.go Personne 2 - coordinateur, 3 phases
├── participant/participant.go Personne 3 - participant, règle du timeout
└── scenario/scenario.go      Personne 4 - scénarios de démo
```

Chaque fichier commence par un commentaire qui indique son responsable, ce qui est déjà fourni et ce qu'il reste à faire.

## Répartition du travail

| Personne | Fichier | À compléter |
| --- | --- | --- |
| 1 | `network/network.go` | `Crash`, `Partition`, `Heal`, `canDeliver` |
| 2 | `coordinator/coordinator.go` | `broadcast`, `collect`, `phaseCanCommit`, `phasePreCommit`, `waitAcks`, `phaseDoCommit` |
| 3 | `participant/participant.go` | `onCanCommit`, `onPreCommit`, `onDoCommit`, `onAbort`, `onTimeout` |
| 4 | `scenario/scenario.go` | `checkConsistency`, `runVoteNo`, `runCoordinatorCrash`, `runPartition` |

Pour trouver tes tâches : `grep -rn "TODO(P1)" .` (remplace P1 par ton numéro).

## Règles pour éviter les conflits

1. **Chacun ne modifie que son fichier.** Un package par personne : les noms de fonctions et de variables ne peuvent pas entrer en collision.
2. **`protocol/protocol.go` est figé.** Il définit les noms partagés (messages, états, constantes). Une modification se décide à 4, puis une seule personne la fait.
3. **On ne change pas les signatures** des fonctions déjà déclarées : les autres packages les appellent.
4. **Pas de dépendance externe.** Bibliothèque standard uniquement, donc pas de conflit dans `go.mod`.
5. **Le projet compile toujours.** Avant chaque commit : `gofmt -w . && go vet ./... && go build ./...`

## Qui dépend de qui

```
main ──> scenario ──> coordinator ──┐
                 ├──> participant ──┼──> protocol
                 ├──> network ──────┤
                 └──> logger ───────┘
```

Le coordinateur et les participants ne connaissent que l'interface `protocol.Network`, jamais le réseau concret. La livraison simple des messages est déjà fournie dans `network`, donc les Personnes 2 et 3 peuvent tester sans attendre la Personne 1.

## Ordre conseillé pour tester

1. Personnes 2 et 3 en premier : `go run . -scenario nominal` doit afficher COMMITTED pour tous.
2. Personne 4 : `vote-no` fonctionne dès que 2 et 3 ont fini.
3. Personne 1 : `coord-crash` et `partition` nécessitent `Crash` et `Partition`.

## Workflow Git conseillé

Une branche par personne (`feat/network`, `feat/coordinator`, `feat/participant`, `feat/scenarios`), fusionnée dans `main` par pull request. Comme chacun travaille dans son propre fichier, les fusions se font sans conflit.

## Simplifications assumées

Le but est de comprendre le mécanisme, pas d'être exhaustif :

- une seule transaction par exécution ;
- pas de protocole de terminaison avec élection d'un nouveau coordinateur : les participants appliquent directement la règle du timeout ;
- s'il manque des ACK en phase 2, le coordinateur annule ;
- les délais sont ralentis (200 ms par message) pour que les logs soient lisibles.
