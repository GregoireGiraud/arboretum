# Arboretum

Arboretum réunit les worktrees de plusieurs dépôts Git et les environnements qui leur sont associés.

## Vocabulaire

**Worktree**

Espace de travail d’un dépôt Git, avec ses propres fichiers et son propre état de travail. Une worktree peut être principale ou liée.

**Worktree principale** (`Primary` dans Arboretum, *main worktree* dans Git)

Worktree d’origine d’un dépôt non nu. Elle reste principale quelle que soit la branche active.
_À éviter_ — branche principale, branche par défaut.

**Worktree liée** (`Linked` dans Arboretum, *linked worktree* dans Git)

Worktree supplémentaire rattachée au même dépôt. Son type est indépendant de l’outil qui l’a créée.
_À éviter_ — worktree temporaire.

**Environnement**

Ensemble des services et ressources associés à une **worktree** pour exécuter ou tester un projet. Une worktree peut exister sans environnement.

**Provenance**

Origine de la création d’une **worktree**, lorsqu’elle est connue.

**Capacité**

Opération qu’Arboretum sait réaliser sur une **worktree** ou son **environnement** dans les conditions présentes.

**Réservation**

Indication temporaire qu’une personne ou un agent utilise une **worktree**. Elle est indépendante du fonctionnement de son **environnement**.

**Référence obsolète**

Entrée administrative que Git conserve pour une **worktree liée** disparue et qu’il considère comme nettoyable.

**Candidate au nettoyage**

**Worktree liée** dont les critères du projet justifient d’examiner la suppression. Une candidature ne constitue pas une autorisation de suppression.

**Environnement préparé**

**Environnement** dont les ressources ont été mises en place pour une **worktree**. Il reste préparé lorsque ses services sont arrêtés.

**Verrou Git**

Protection d’une **worktree liée** contre certaines opérations de retrait ou de nettoyage. Un verrou ne signale pas nécessairement une **réservation** et laisse les fichiers modifiables.

**Projet**

Ensemble formé par une **worktree principale** et ses **worktrees liées**. Deux clones indépendants du même dépôt distant constituent deux projets.

**Racine de découverte**

Dossier à partir duquel Arboretum recherche les **projets**.

**Projet épinglé**

**Projet** placé en tête de l’inventaire selon l’ordre choisi par l’utilisateur.

**Projet exclu**

**Projet** absent de l’inventaire, des compteurs et des conseils automatiques des agents.

**Préparation**

Mise en place des dépendances ou ressources nécessaires pour travailler dans une **worktree**. Elle peut suffire à elle seule ou précéder le démarrage de services.

**Recette**

Commande fournie par le projet pour préparer, démarrer, examiner, arrêter ou nettoyer un **environnement**.

**Confiance durable**

Autorisation locale et révocable d’exécuter les **recettes** d’un **projet** dans ses worktrees, y compris après modification de ces recettes.
