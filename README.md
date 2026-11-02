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
go run . -scenario all           # lance les 5 scénarios à la suite
go build ./... && go vet ./...   # vérifie que tout compile
go test ./...                    # vérifie le résultat des 5 scénarios
go run -race . -scenario all     # détecteur de data races
go test -race ./...
```

Sous Windows, `-race` a besoin de cgo, donc d'un compilateur C (`gcc`, par exemple MinGW-w64) dans le `PATH`. Sous Linux et macOS, il fonctionne directement.

## Les 5 scénarios

| Nom | Ce qui se passe | Résultat attendu | Ce qu'on montre |
| --- | --- | --- | --- |
| `nominal` | Tout le monde vote oui | Tous COMMITTED | Le déroulé des 3 phases |
| `vote-no` | P2 vote non | Tous ABORTED | L'atomicité : un non suffit |
| `coord-crash` | Le coordinateur crashe après PreCommit | Tous COMMITTED | **L'avantage du 3PC** : pas de blocage, P1 est élu et termine la transaction |
| `crash-mid` | Le coordinateur crashe pendant PreCommit : seul P1 le reçoit | Tous COMMITTED | **Le protocole de terminaison** : P1, préparé, est élu et fait valider tout le monde |
| `partition` | Réseau coupé en {COORD, P1} / {P2, P3}, puis crash | P1 COMMITTED, P2 et P3 ABORTED | **La limite du 3PC** : chaque côté élit son coordinateur et décide différemment |

## Protocole de terminaison

Quand un participant n'a plus de nouvelles du coordinateur (timeout) :

1. il demande leur état aux autres (`STATE_REQ`). Celui qui reçoit cette demande répond par son état (`STATE_REPLY`) et lance lui aussi la terminaison ;
2. élection : parmi ceux qui ont répondu, plus lui-même, le plus petit ID devient le nouveau coordinateur. Il n'y a pas de vote : chacun fait le même calcul ;
3. le nouveau coordinateur applique la règle de Skeen. Si quelqu'un est préparé, tout le monde avait voté oui : il envoie `PRE_COMMIT`, attend les `ACK`, puis envoie `DO_COMMIT`. Sinon, personne n'a pu valider : il envoie `ABORT` ;
4. les autres attendent sa décision. S'il tombe en panne à son tour, leur timeout relance une nouvelle élection.

Le nouveau coordinateur refait PreCommit avant DoCommit, comme le vrai : personne ne valide tant qu'un autre est encore en attente. Si le nouveau coordinateur tombe en panne entre les deux, le suivant trouvera des participants préparés et validera aussi.

Le code est dans `participant/participant.go` (`onTimeout`, `onStateReq`, `terminate`).

## Réponses aux questions

### Exercice 1 - Recherche théorique

**Q1. Quelle garantie de cohérence (forte, éventuelle, causale) est assurée par votre algorithme ?**

Forte. Tous les nœuds appliquent la même décision, et une transaction validée l'est partout (atomicité). Cette garantie ne tient que si les hypothèses sont respectées, notamment l'absence de partition.

**Q2. Quelle hypothèse de synchronisation (synchrone, partiellement synchrone, asynchrone) fait l'algorithme ?**

Synchrone. Les délais de messages sont supposés bornés, ce qui rend les timeouts fiables pour détecter une panne. Sur un réseau asynchrone, un message simplement lent est pris pour une panne, et la règle de timeout peut alors produire des décisions contradictoires. C'est la raison pour laquelle Paxos ou Raft visent plutôt le modèle partiellement synchrone.

### Exercice 2 - Démonstration en Go

**Q1. Quelle partie de votre algorithme avez-vous choisi d'implémenter ?**

Le protocole complet côté coordinateur et participants : les 3 phases (CanCommit, PreCommit, DoCommit) et l'annulation. Nous avons aussi implémenté ce qui rend le 3PC non bloquant : le protocole de terminaison, en version simplifiée. Quand le coordinateur ne répond plus, les participants s'échangent leur état et le plus petit ID joignable devient le nouveau coordinateur. Il applique la règle de Skeen : si un participant est préparé, il refait PreCommit puis DoCommit pour tout le monde, sinon il annule. Le réseau simulé permet d'injecter des pannes franches et des partitions.

**Q2. Votre code permet-il de visualiser un scénario de consensus ?**

Oui. Chaque message envoyé, reçu ou perdu et chaque changement d'état est affiché avec l'heure et une couleur par nœud. Un résumé final donne l'état de chaque participant et indique si la décision est cohérente. Les 5 scénarios montrent le déroulé normal, l'annulation sur un vote non, l'avantage du 3PC (crash du coordinateur sans blocage), le protocole de terminaison (crash au milieu de PreCommit, rattrapé par l'élection d'un nouveau coordinateur) et la limite du 3PC (incohérence en cas de partition).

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
    └── scenario_test.go         tests des 5 scénarios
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
- élection simplifiée : le nouveau coordinateur est le plus petit ID joignable, sans message d'élection dédié ;
- un nœud en panne ne redémarre jamais (pas de reprise après panne) ;
- s'il manque des ACK en phase 2, le coordinateur annule ;
- les délais sont ralentis (200 ms par message) pour que les logs soient lisibles.
