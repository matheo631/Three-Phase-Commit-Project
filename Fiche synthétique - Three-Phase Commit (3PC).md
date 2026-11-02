# Fiche synthétique - Three-Phase Commit (3PC)

CPE Lyon - 4ICS - TP Recherche et Programmation Distribuée · Oct 12, 2026 · @matheo

## Contexte

Le Three-Phase Commit est un protocole de **validation atomique** : tous les nœuds d'une transaction distribuée prennent la même décision, *commit* ou *abort*. Il a été proposé par Dale Skeen au début des années 1980.

Il corrige le défaut principal du Two-Phase Commit (2PC) : le **blocage**. En 2PC, si le coordinateur tombe en panne après que les participants ont voté « oui », ceux-ci ne peuvent ni valider ni annuler. Ils restent bloqués, ressources verrouillées, jusqu'au retour du coordinateur.

## Principe de fonctionnement

Un **coordinateur** pilote N **participants**. La décision se prend en trois échanges successifs.

1. **CanCommit (vote)** : le coordinateur demande à chaque participant s'il peut valider. Chacun répond oui ou non. Un seul « non », ou un silence au-delà du timeout, entraîne un *abort* général.
2. **PreCommit (pré-validation)** : si tous ont voté oui, le coordinateur envoie *PreCommit*. Les participants passent à l'état **préparé** et renvoient un *ACK*.
3. **DoCommit (validation)** : après réception de tous les ACK, le coordinateur envoie *DoCommit*. Les participants valident réellement et confirment.

Par rapport au 2PC, la seule nouveauté est la phase PreCommit : elle annonce la décision à tous **avant** que quiconque ne l'applique.

## Propriété clé : le non-blocage

Aucun état d'un participant n'est voisin à la fois de « commit » et de « abort ». Un participant qui perd le contact avec le coordinateur n'est donc jamais bloqué : il décide selon l'état où il se trouve.

| État du participant au timeout | Ce qu'il sait | Décision |
| --- | --- | --- |
| Initial (n'a pas voté) | Rien n'a commencé | Abort |
| En attente (a voté oui) | Il n'a pas reçu PreCommit, donc il n'a pas envoyé d'ACK : le coordinateur n'a pas pu envoyer DoCommit, personne n'a encore validé | Abort |
| Préparé (a reçu PreCommit) | Tout le monde a voté oui | Commit |

Ces règles locales ne suffisent que si tous les participants ont reçu les mêmes messages. Si le coordinateur tombe en panne au milieu de l'envoi de PreCommit, certains sont préparés et d'autres non. Les participants restants élisent alors un nouveau coordinateur, qui collecte les états de chacun : si au moins un participant est préparé, il fait valider tout le monde, sinon il annule. C'est le **protocole de terminaison**.

## Hypothèses et fautes tolérées

Le 3PC tolère les **pannes franches** (*crash-stop*) : un nœud s'arrête et ne répond plus. Il ne tolère **ni les fautes byzantines** (nœud qui ment ou envoie des messages incohérents), **ni les partitions réseau**.

Il repose sur trois hypothèses :

- les délais de transmission sont bornés et connus ;
- un timeout signifie toujours une panne, jamais un simple retard ;
- au moins un participant reste joignable pour terminer la transaction.

## Avantages et limites

| Avantages | Limites |
| --- | --- |
| Non bloquant en cas de panne du coordinateur | Incohérence possible en cas de partition réseau |
| Atomicité stricte : tout ou rien | Un aller-retour réseau de plus que le 2PC, donc plus de latence |
| Principe simple, proche du 2PC | Hypothèse synchrone irréaliste sur un vrai réseau |
| Règles de timeout locales et déterministes | Pas de tolérance aux fautes byzantines |

La limite majeure est la partition : si une partie des participants reçoit PreCommit et l'autre non, le premier groupe valide sur timeout et le second annule. Le protocole échange donc la sûreté contre la non-blocance.

## Réponses aux questions

**Question 1 - Garantie de cohérence : forte.** Tous les nœuds appliquent la même décision, et une transaction validée l'est partout (atomicité). Cette garantie ne tient que si les hypothèses sont respectées, notamment l'absence de partition.

**Question 2 - Hypothèse de synchronisation : synchrone.** Les délais de messages sont supposés bornés, ce qui rend les timeouts fiables pour détecter une panne. Sur un réseau asynchrone, un message simplement lent est pris pour une panne, et la règle de timeout peut alors produire des décisions contradictoires. C'est la raison pour laquelle Paxos ou Raft visent plutôt le modèle partiellement synchrone.

## Utilisation réelle

Le 3PC est surtout un protocole de référence académique : il est rarement déployé tel quel, à cause de sa fragilité face aux partitions et de son coût en latence. L'industrie a résolu le problème du blocage autrement.

- **2PC classique** : standard XA, ou `PREPARE TRANSACTION` dans PostgreSQL, en acceptant le risque de blocage.
- **2PC sur un coordinateur répliqué par consensus** : Google Spanner exécute un 2PC entre groupes Paxos, ce qui rend le coordinateur tolérant aux pannes. C'est aussi l'idée du *Paxos Commit* de Gray et Lamport.

À retenir : plutôt que d'ajouter une phase comme le 3PC, l'industrie supprime le blocage du 2PC en répliquant le coordinateur.
