# Séparer le retrait manuel du nettoyage collectif

Une worktree peut devenir inutile alors que sa revue est encore ouverte. L’utilisateur doit pouvoir retirer individuellement une worktree liée après avoir vu les risques et confirmé son choix, même lorsque les critères de nettoyage collectif échouent. Pour une revue ouverte, la branche locale est conservée par défaut afin de faciliter la reprise.

## Conséquences

- Seule une revue fusionnée correspondant au travail local terminé peut rendre une worktree éligible au nettoyage collectif. Les modifications non commitées, les commits non publiés, une réservation active, un verrou Git ou un état distant incertain excluent cette éligibilité.
- Une revue fermée sans fusion ou encore ouverte exige une confirmation individuelle. Sans revue, le retrait nécessite un examen manuel.
- La confirmation expose les risques détectés, les ressources concernées et le sort de la branche. La présence d’une revue ne garantit pas que le travail local est publié.
