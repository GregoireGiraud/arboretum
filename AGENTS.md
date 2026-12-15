# Travailler sur Arboretum

- Lire le [glossaire](GLOSSARY.md) et les [décisions de conception](docs/README.md) avant de modifier le comportement. Distinguer la version disponible de la cible 0.3.0.
- Rédiger en français la documentation et les descriptions de PR. Conserver les identifiants, les commentaires du code et les tests en anglais.
- Le moteur Go et le tableau de bord embarqué vivent dans `cmd/arb`. Centraliser les règles métier pour que la CLI et le tableau de bord appliquent les mêmes contrôles. Le plugin sous `plugins/` conseille les agents et délègue ces opérations à la CLI.
- Utiliser des dépôts temporaires et des données isolées pour les scénarios de retrait, réservation, confiance et migration. Ne jamais utiliser les worktrees de développement comme données de test.
- Pour une modification Go, lancer `make format`, examiner le diff, puis lancer `make test` et `make build`. Pour le tableau de bord, consulter [le parcours de vérification](.agents/skills/verify-arboretum/features/dashboard.md) et utiliser `make verify-dashboard`.
- Expliquer dans la PR les effets sur les installations existantes, les vérifications réalisées et les limites observées. Un changement de documentation seul ne clôture pas une issue d’implémentation.
