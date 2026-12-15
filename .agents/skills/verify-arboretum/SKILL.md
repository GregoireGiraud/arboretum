---
name: verify-arboretum
description: Vérifier la CLI et le tableau de bord sur des dépôts Git isolés et enregistrer les résultats.
---

# Vérifier Arboretum

1. Dans ce dossier, lancer `npm ci` et `npx playwright install chromium`. Installer aussi `mkcert` et `certutil` pour HTTPS. Vérifier la disponibilité du port 18443.
2. À la racine du dépôt, ouvrir une seule session par checkout avec `make verify-on`. Vérifier le marqueur et la Primary avec `make verify-status`. Recréer uniquement les données isolées avec `make verify-reset` si nécessaire.
3. Suivre les [parcours](features/README.md) avec `make verify-demo` et `make verify-dashboard`. Ne jamais effectuer de test destructif sur un projet réel.
4. Examiner `proof.md`, les captures et les vidéos sous `.verify/evidence/<branche>`. Les chemins personnels de l’inventaire sont abrégés.
5. Exécuter `make verify-off` même après échec. Vérifier que les preuves sont conservées.

Le pilote isole HOME et les répertoires XDG. HTTPS utilise une autorité de test et une base NSS privées. Conserver le kit partagé `kit/demo-kit.mjs` intact.
