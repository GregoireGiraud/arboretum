# Gérer les worktrees Git sans configuration préalable

Réserver toutes les opérations aux worktrees créées par Arboretum empêche de travailler sur celles qui existent déjà ou proviennent d’un autre outil. Arboretum doit permettre les opérations Git de base sans configuration ni modification des fichiers du projet, en tenant compte des opérations possibles sur chaque type de worktree. Il peut aussi piloter un environnement dès lors qu’il sait le rattacher à la bonne worktree et exécuter l’action de façon fiable.
