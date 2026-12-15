---
name: setup
description: Intégrer un projet à Arboretum, définir la préparation, les profils et les previews et prouver leur isolation.
---

# Intégrer le dépôt

Examiner `arb doctor`, `arb list`, les commandes du projet et ses protections existantes. Pour Git seul, conserver le dépôt sans configuration. Pour une préparation ponctuelle utile, déclarer uniquement `bootstrap`. Pour les services, suivre le [contrat des profils](../../../../README.md#environnements).

- Identifier la branche de base et les besoins réels de QA et de preview. Laisser les limites dans les préférences personnelles.
- Vérifier `ARB_PRIMARY`, `ARB_PATH`, `ARB_ID` et la propriété Git avant chaque mutation. Traiter les autres variables comme des données. Distinguer explicitement les commandes facultatives de la Primary.
- Isoler ports, réseaux, volumes, caches, secrets et données de test. Rendre les démarrages répétables. Garder la réinitialisation des données distincte. Ne jamais partager la base de développement.
- Vérifier l’identité du serveur avant de communiquer son URL. Publier sur la boucle locale avec HTTPS ou sur localhost en HTTP si OAuth le requiert. Renvoyer un objet JSON avec `state` et éventuellement `url` et `memory_bytes`.
- Demander à l’utilisateur d’examiner et d’autoriser les recettes. Démontrer deux worktrees indépendantes, les écritures isolées, le redémarrage web, la conservation de la QA et des preuves et la Primary inchangée. Documenter les contrôles manquants.

Préserver les worktrees existantes et l’ancien fonctionnement pendant la migration.
