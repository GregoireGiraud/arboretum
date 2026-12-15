---
name: worktrees
description: Choisir et réserver une worktree Git avec arb, préparer les tests, ouvrir une preview ou examiner les possibilités de nettoyage.
---

# Choisir la worktree

Lancer `arb doctor`, `arb check --json` et `arb advise`. Inspecter la branche et les changements locaux. En cas de migration partielle, suivre les consignes du dépôt pour ses anciennes worktrees. N’appliquer qu’un seul mécanisme de réservation. Si la CLI manque, le signaler.

1. Pour une simple exploration, ne rien créer ni réserver. Poursuivre la mission dans sa worktree existante, sinon privilégier la Primary libre.
2. Si une autre mission occupe la Primary, utiliser `arb create BRANCHE`, éventuellement avec `--from`. Préciser `--project CHEMIN` si nécessaire. Si une limite est atteinte, présenter les options à l’utilisateur.
3. Avant de modifier des fichiers, réserver avec `arb reserve CHEMIN --agent SESSION` en utilisant un identifiant unique. Renouveler avec la même commande avant expiration. En cas de conflit, choisir une autre worktree ou consulter l’utilisateur. Ne jamais forcer la libération d’une autre session.
4. Ajouter `--agent SESSION` aux opérations pendant la réservation. Pour de la documentation, Git suffit. Préparer avec `arb bootstrap CHEMIN` si nécessaire, ou utiliser `arb up CHEMIN` pour la QA et `--profile web` pour une preview déclarée. Si les recettes sont désactivées, laisser l’utilisateur les autoriser. Ne jamais s’autoriser ni contourner le refus.
5. Contrôler `arb status CHEMIN --json`, vérifier les parcours du projet et conserver les preuves. Ouvrir la preview avec `arb open CHEMIN` sur demande.
6. Arrêter uniquement les services temporaires lancés pour la mission avec `arb down CHEMIN`. Conserver les previews demandées. Libérer sa propre réservation avec `arb release CHEMIN --agent SESSION`, y compris en cas d’échec.

Pour examiner le nettoyage, lancer `arb cleanup` sans application. Ne supprimer aucune worktree, branche ou volume de sa propre initiative. Vérifier les risques et demander une décision pour chaque retrait manuel.
