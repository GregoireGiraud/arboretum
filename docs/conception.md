# Conception d’Arboretum 0.3.0

Cette cible est suivie dans [l’issue #12](https://github.com/GregoireGiraud/arboretum/issues/12). Consulter le [glossaire](../GLOSSARY.md) pour les termes métier et le [prototype interactif](https://github.com/GregoireGiraud/arboretum/blob/e411d6e1f073230378a67732283fe9f14f14ecc0/cmd/arb/prototype-ui.html) pour les variantes. Ouvrir `prototype-ui.html` depuis la branche `prototype/0.3-dashboard` et utiliser les flèches pour comparer les fenêtres. Les données y sont simulées.

## Inventaire

Conserver la vue compacte A et sa recherche dans le bandeau. Sur la ligne d’un projet replié, montrer le nombre de worktrees et les compteurs non nuls de services actifs, de réservations et de dossiers modifiés. Distinguer visuellement Primary et Linked.

Déplier le détail sous la worktree en trois colonnes (A.2) pour Git, l’environnement et la réservation. Garder les actions accessibles depuis la ligne repliée.

## Actions et glossaire

Regrouper les actions par intention (A.2.2). Distinguer les opérations courantes des retraits avec des libellés, des icônes et des couleurs. Expliquer les conséquences avant confirmation selon la [décision sur le retrait manuel](adr/0007-separer-retrait-manuel-et-nettoyage.md).

Organiser le glossaire par thèmes avec des schémas (A.2.2).

## Configuration

Présenter les réglages en tableau compact (A.2.3), avec valeur effective et provenance. Permettre de filtrer les personnalisations, de modifier les préférences personnelles et de rétablir les valeurs par défaut.

Afficher la configuration partagée en lecture seule. Indiquer le chemin exact du fichier `arboretum.toml` dans la Primary pour permettre sa modification depuis un éditeur.

## Découverte et ordre des projets

La recherche descend par défaut jusqu’à trois niveaux sous chaque racine. Cette profondeur est configurable. Dès qu’un dépôt est trouvé, Git fournit ses worktrees, y compris hors des racines. Le parcours s’arrête à ce dépôt. Une racine explicite permet de cibler un dépôt imbriqué.

Le parcours ignore les dossiers techniques tels que `.git`, `node_modules`, `vendor`, `.venv` et `.cache`. Il ne suit pas les liens symboliques rencontrés en chemin. Une racine explicitement déclarée peut être un lien symbolique.

Les exclusions s’appliquent à l’inventaire de la CLI, au tableau de bord, aux compteurs et aux conseils automatiques du plugin. Les projets épinglés apparaissent dans l’ordre choisi. Les autres suivent un tri configurable, alphabétique par défaut. Les [projets homonymes](adr/0008-identifier-les-projets-par-leur-primary.md) restent distincts.

## Préférences personnelles

La CLI et le tableau de bord partagent un fichier personnel unique, normalement situé dans `~/.config/arboretum/config.toml`. Il regroupe les préférences générales et les réglages personnels propres à un projet, y compris si celui-ci ne fournit aucun fichier partagé.

La CLI doit permettre de consulter les valeurs effectives, de limiter la vue aux personnalisations, de modifier ou réinitialiser une préférence personnelle, d’épingler un projet et de gérer les exclusions.

## Environnement de la Primary

Un projet peut déclarer des commandes de démarrage et d’arrêt propres à la Primary. Seules les actions déclarées sont proposées. Le projet peut ainsi réutiliser son environnement de développement habituel sans lui imposer la préparation isolée des Linked.

## Confiance dans les recettes

Sans recette, aucune demande. Sinon, proposer d’autoriser ou de révoquer [l’exécution pour tout le projet](adr/0010-confiance-dans-les-recettes.md). Tant que l’utilisateur ne l’a pas autorisée, ignorer aussi les sondes fournies par le projet et indiquer que leur état est inconnu.

## Travail des agents

Le plugin conserve deux compétences, l’une pour travailler au quotidien et l’autre pour intégrer un projet. Au démarrage, le hook conseille brièvement les agents dans tout dépôt Git non exclu, même sans configuration.

Une exploration seule ne crée ni worktree ni réservation. Avant de modifier des fichiers, l’agent réserve la worktree pertinente, y compris la Primary. Il privilégie la Primary disponible, poursuit une mission dans la worktree qui lui correspond déjà et crée une Linked si un autre travail occupe la Primary. Il libère la réservation en fin de mission.

L’agent prépare uniquement ce que la mission exige. Il peut arrêter les services lancés pour sa mission, sauf demande de conservation. Il préserve les previews de revue et les environnements utilisés par d’autres agents. En cas de limite atteinte, il présente les possibilités de récupération sans supprimer de worktree ni de volume de sa propre initiative.

## Distribution du plugin

Le nom proposé pour le plugin est `arboretum-worktrees`, avec les compétences `worktrees` et `setup`. Valider les identifiants dans Codex, Claude Code et Copilot avant la bascule des catalogues. Le produit reste Arboretum et la commande reste `arb`.
