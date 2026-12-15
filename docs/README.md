# Documentation d’Arboretum

Le [guide principal](../README.md) décrit la version disponible. Le [glossaire](../GLOSSARY.md) et la [conception](conception.md) présentent la cible 0.3.0 suivie dans [l’issue #12](https://github.com/GregoireGiraud/arboretum/issues/12). La fusion de ces documents ne livre aucune commande.

## Ruptures à anticiper

| Sujet | 0.2.0 | Cible 0.3.0 |
|---|---|---|
| `create` avec profils | Prépare et démarre par défaut | Crée la worktree Git seule |
| `prune` | Peut supprimer la worktree et la branche locale | Nettoie les références Git obsolètes |
| `cleanup` | Fonction portée par `prune` | Évalue les candidates au nettoyage |
| Limites | Worktrees gérées, limite du dépôt | Préférences personnelles, trois Linked et trois environnements préparés en plus de la Primary par défaut |
| Confiance | Empreintes des fichiers | Autorisation durable révocable par projet |

Avant de migrer, vérifier les scripts qui appellent `prune` ou attendent un environnement actif après `create`. La livraison fonctionnelle devra documenter et tester la migration des données existantes ainsi que le retour arrière.

## Décisions de conception

- [0001 · Gérer les worktrees Git sans configuration préalable](adr/0001-gerer-les-worktrees-sans-configuration.md)
- [0002 · Séparer les préférences personnelles de la configuration du projet](adr/0002-separer-preferences-et-configuration-projet.md)
- [0003 · Réunir les consignes pour les agents dans le plugin Arboretum](adr/0003-unifier-accompagnement-agents.md)
- [0004 · Évaluer chaque opération sans adoption préalable](adr/0004-evaluer-chaque-operation.md)
- [0005 · Distinguer le nettoyage Git du retrait d’une worktree](adr/0005-distinguer-les-nettoyages.md)
- [0006 · Compter les worktrees et les environnements préparés par projet](adr/0006-compter-les-ressources-par-projet.md)
- [0007 · Séparer le retrait manuel du nettoyage collectif](adr/0007-separer-retrait-manuel-et-nettoyage.md)
- [0008 · Identifier chaque projet par le chemin canonique de sa Primary](adr/0008-identifier-les-projets-par-leur-primary.md)
- [0009 · Créer la worktree sans démarrer l’environnement](adr/0009-creer-sans-demarrer.md)
- [0010 · Autoriser les recettes une fois par projet](adr/0010-confiance-dans-les-recettes.md)
