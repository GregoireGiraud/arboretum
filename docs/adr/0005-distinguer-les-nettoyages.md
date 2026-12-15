# Distinguer le nettoyage Git du retrait d’une worktree

Le nom `prune` désigne actuellement dans Arboretum une opération pouvant supprimer une worktree et sa branche locale, alors que Git l’emploie pour les références administratives obsolètes. Pour éviter cette ambiguïté, la cible réserve `prune` au sens Git et confie à `cleanup` la recherche de candidates au nettoyage. L’arrêt de l’environnement (`down`), le retrait de la worktree avec conservation de la branche (`remove`) et la suppression avec ses ressources (`destroy`) restent des intentions distinctes.
