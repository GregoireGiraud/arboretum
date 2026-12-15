# Plugin Arboretum Worktrees

Le plugin 0.3.0 utilise la CLI `arb` installée séparément. Vérifier `arb doctor`, Git, Bash et Python 3 dans le contexte de l’agent. La version du plugin doit correspondre à celle de la CLI.

| Composant | Rôle |
|---|---|
| [worktrees](skills/worktrees/SKILL.md) | Choix, réservation, tests et fin de session |
| [setup](skills/setup/SKILL.md) | Intégration de la préparation et des environnements |
| SessionStart | Conseil local en lecture seule, y compris sans configuration du dépôt |

## Distribution

Le catalogue AI Tooling doit référencer le nom `arboretum-worktrees`, le dossier `plugins/arboretum` et la révision 0.3.0 dans les trois clients. Après cette mise à jour, installer selon le client.

```sh
codex plugin add arboretum-worktrees@ai-tooling
claude plugin install arboretum-worktrees@ai-tooling
copilot plugin install arboretum-worktrees@ai-tooling
```

Désactiver l’ancienne installation pour éviter deux conseils de session. Conserver les outils propres aux dépôts en attente de migration. Tester une nouvelle session dans un dépôt, puis dans une Linked externe et dans un projet exclu. Le dernier doit rester silencieux.

Le hook appelle `arb context` et ne démarre aucun service. Un binaire manquant ou trop lent produit un conseil de repli. La détection des exclusions nécessite une CLI fonctionnelle.
