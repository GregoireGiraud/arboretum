# Compter les worktrees et les environnements préparés par projet

Arrêter des services libère de la mémoire, mais les volumes et les dépendances peuvent toujours occuper du disque. Arboretum comptera séparément les worktrees liées et leurs environnements préparés, y compris ceux qui sont arrêtés, quelle que soit la provenance de la worktree. Les deux limites auront une valeur par défaut de trois par projet, en plus de la Primary.

Une création externe peut entraîner un dépassement. Arboretum le signalera et bloquera les opérations qui aggraveraient ce dépassement, sans supprimer automatiquement l’existant.
