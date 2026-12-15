# Créer la worktree sans démarrer l’environnement

Une modification de documentation ne justifie pas le coût d’une pile applicative. La création se limitera par défaut à Git, même si le projet fournit des profils. La préparation seule et le démarrage seront des choix explicites.

Les opérations Git et la coordination entre agents restent disponibles sans configuration du dépôt. Un projet peut fournir uniquement une préparation lorsque celle-ci mérite d’être automatisée, sans déclarer de service persistant. Make est une convention facultative et Arboretum ne déduit aucune opération de la présence de fichiers Docker Compose, Composer ou npm.
