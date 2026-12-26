# Arboretum

Gérez les worktrees de vos projets Git sous Linux ou WSL2. La CLI fonctionne sans serveur et sans configuration du dépôt. Le tableau de bord HTTPS et le plugin pour agents sont facultatifs.

Ce guide concerne la 0.3.0. Si vous utilisez déjà Arboretum, commencez par la [migration](#migrer-depuis-la-020). Vérifiez la version de la dernière archive publiée avant de suivre les exemples. Si elle est antérieure, compilez cette révision.

## Installer Arboretum

Sous Linux ou WSL2, installez Git 2.36 ou ultérieur et GitHub CLI. Sous Ubuntu 22.04, utilisez `ppa:git-core/ppa`. Dans un dossier vide, remplacez `amd64` par `arm64` si nécessaire.

```sh
gh release download -R GregoireGiraud/arboretum -p 'arboretum-*-linux-amd64.tar.gz' -p SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS && tar -xzf arboretum-*-linux-amd64.tar.gz arb && install -Dm755 arb ~/.local/bin/arb
```

Pour vérifier également la provenance avant extraction, exécutez `gh attestation verify arboretum-*.tar.gz -R GregoireGiraud/arboretum` entre les deux commandes.

Ajoutez `export PATH="$HOME/.local/bin:$PATH"` au profil du shell et redémarrez votre éditeur. Vérifiez avec `arb --version` et `arb doctor`. Pour mettre à jour, lancez `arb dashboard stop`, répétez l’installation dans un nouveau dossier vide et relancez `arb dashboard`. Conservez la base SQLite et les archives.

### Compiler depuis les sources

Avec GNU Make et Go 1.27.5 ou ultérieur, compilez la branche `main`.

```sh
git clone https://github.com/GregoireGiraud/arboretum.git
cd arboretum
make build
install -Dm755 bin/arb "$HOME/.local/bin/arb"
export PATH="$HOME/.local/bin:$PATH"
command -v arb
arb --version
arb doctor
arb list
```

## Commencer dans un dépôt Git

```sh
arb list
arb check --json
arb advise
arb create feature/search
arb reserve feature/search --agent session-1
arb status feature/search --json
arb release feature/search --agent session-1
```

La Primary est la worktree d’origine, indépendamment de la branche. Les Linked peuvent provenir de Git, d’un IDE ou d’Arboretum. Aucune adoption préalable. Utilisez le chemin complet en cas de branche ambiguë ou de HEAD détaché. Pour choisir un autre projet, ajoutez `--project` avec le chemin de sa Primary.

La création réutilise la branche locale ou la référence `origin` déjà connue. Sinon, elle crée la branche depuis `--from`, la base configurée ou `HEAD`, dans cet ordre. Actualisez vos références distantes avec Git si nécessaire. Pour préparer ou démarrer immédiatement, ajoutez respectivement `--prepare` ou `--up`.

Renouvelez la réservation en répétant la commande avec le même agent avant son expiration (20 minutes par défaut). Ajoutez `--agent session-1` aux opérations pendant la réservation. Une intervention humaine avec `arb release CHEMIN --force` libère la réservation sans arrêter les services ni retirer un verrou Git.

![Inventaire Git isolé](docs/demo/inventory.png)

## Préférences personnelles

Le fichier `~/.config/arboretum/config.toml` suit `XDG_CONFIG_HOME`. Sans racine, la recherche commence dans le dépôt courant ou dans le dossier courant. Elle descend jusqu’à trois niveaux, s’arrête au premier dépôt et retrouve ses Linked via Git. Les dossiers techniques et les liens symboliques intermédiaires sont ignorés. Une racine explicite peut viser un lien ou un dépôt imbriqué.

```toml
roots = ["~/www", "~/src"]
worktree_home = "~/worktrees"

[discovery]
depth = 3
exclude = ["~/www/archives"]

[display]
pinned = ["~/www/app"]
sort = "name"

[limits]
worktrees = 3
prepared = 3

[reservation]
duration = "20m"

[dashboard]
port = 8443
```

`WT_ROOTS` (séparateur `:`) et `WT_HOME` priment sur les réglages enregistrés. La CLI accepte les listes séparées par des virgules. Les projets épinglés précèdent les autres, triés par nom ou par nombre de worktrees (`count`). Les exclusions s’appliquent aussi aux agents.

```sh
arb config show
arb config show --overrides
arb config set display.sort count
arb config set limits.worktrees 5 --project app
arb config unset limits.worktrees --project app
arb pin app
arb unpin app
arb exclude ~/www/archives
arb include ~/www/archives
```

Seules les limites se règlent aussi par projet. Chacune autorise trois emplacements supplémentaires par défaut, hors Primary. Une Linked externe compte. Arrêter un environnement préparé conserve son emplacement. Si une création externe dépasse la limite, les worktrees existantes restent accessibles.

## Environnements

Placez `arboretum.toml` à la racine de la Primary uniquement si le projet fournit des réglages techniques. Pour préparer une fois sans service persistant, une clé racine `bootstrap = ["make", "arb-bootstrap"]` suffit. Une commande `clean` peut aussi être déclarée à la racine.

```toml
[git]
base = "origin/main"

[primary]
up = ["make", "up"]
down = ["make", "down"]

[web]
primary_url = "https://app.local"

[environment]
default_profile = "qa"

[profiles.qa]

[profiles.web]
depends_on = ["qa"]

[archive]
paths = [".verify/evidence"]
```

Les commandes facultatives `primary.up`, `primary.down` et `primary.status` concernent le dossier d’origine. Pour les Linked, les profils invoquent par défaut `make arb-bootstrap`, `make arb-up`, `make arb-down`, `make arb-status` et `make arb-clean`. Remplacez `up`, `down` et `status` dans chaque profil par des tableaux d’arguments si besoin. L’exécution a lieu dans la Primary, sans interprétation des arguments par un shell.

Vérifiez la cible avant toute mutation. Les variables transmises sont `ARB_PRIMARY`, `ARB_PATH`, `ARB_ID`, `ARB_HOST`, `ARB_PROJECT`, `ARB_BRANCH` et `ARB_PROFILE`. Isolez les services, données et volumes. Rendez les commandes répétables. Une sonde renvoie uniquement un objet JSON tel que :

```json
{"state":"running","url":"https://demo.app.localhost","memory_bytes":12582912}
```

Signalez `stopped` après arrêt. Une sonde indisponible donne `unknown`. La preview accepte HTTPS sur un sous-domaine de `.localhost` et HTTP sur `localhost` ou `127.0.0.1` avec port explicite pour les redirections OAuth. Le projet gère TLS et la disponibilité.

**L’autorisation donne aux recettes actuelles et futures de toutes les branches les droits de votre utilisateur**, y compris aux sondes appelées lors d’une consultation. Examinez les contributions externes. Sans accord, aucune recette ne s’exécute. Révoquez l’accord avant de travailler sur du code non fiable.

```sh
arb trust --approve
arb up feature/search --profile web
arb open feature/search
arb down feature/search
arb trust --revoke
```

## Tableau de bord et WSL2

Installez `mkcert`, `libnss3-tools` et `wslu` pour `wslview` sous WSL2, ou `xdg-open` sur Linux. Gardez les projets dans le système de fichiers Linux.

1. Lancez `mkcert -install` dans Linux et localisez le certificat avec `mkcert -CAROOT`.
2. Sous WSL2, copiez uniquement `rootCA.pem` vers Windows sous le nom `arboretum-root.cer`. Ne partagez jamais `rootCA-key.pem`. Comparez les empreintes des certificats.
3. Importez uniquement votre propre autorité dans PowerShell et notez son empreinte pour une suppression ultérieure. Elle peut émettre des certificats pour tout domaine.

```powershell
Import-Certificate -FilePath .\arboretum-root.cer -CertStoreLocation Cert:\CurrentUser\Root
```

Redémarrez le navigateur. Lancez `arb dashboard` avec la redirection localhost de WSL activée. Le lien de connexion à usage unique expire après une minute. Ne le partagez pas. Relancez la commande pour une nouvelle session. Consultez `arb dashboard status` et `arb dashboard stop`. L’arrêt invalide les sessions sans arrêter les projets.

Dans le bandeau, recherchez une branche ou un chemin. Dépliez une ligne pour voir Git, l’environnement et la réservation. Le menu ⋯ donne accès aux actions. Dans Settings, consultez la provenance des valeurs et réinitialisez les préférences personnelles. Redémarrez le serveur après un changement de port.

La Primary reste en tête du projet. Cliquez sur l’URL pour ouvrir l’environnement ou sur Copy pour la copier. La date de création figure dans le détail Git. Pour Remove et Delete, confirmez l’arrêt des sessions puis validez. Delete conserve la branche locale sauf choix explicite.

Les actions du menu continuent sur le serveur, même après rechargement de la page. La ligne indique si l’action attend ou s’exécute. Le tableau accepte trois exécutions simultanées et met en attente les actions qui partagent un verrou de dépôt. Une deuxième action sur la même worktree est refusée. Le dernier résultat de chaque worktree reste visible deux minutes dans la session. Si l’archivage échoue, examinez l’erreur avant de confirmer la perte des preuves.

`arb dashboard stop` refuse les nouvelles actions, annule celles en attente et attend la fin des actions démarrées. Aucun historique ne survit à l’arrêt. Les commandes CLI restent synchrones.

![Détail d’une worktree liée](docs/demo/dashboard.png)

En cas d’erreur, vérifiez `dashboard.log` dans le dossier de données et le port choisi. Sans session, le test suivant doit renvoyer HTTP 403.

```sh
curl --resolve worktrees.localhost:8443:127.0.0.1 --cacert "$(mkcert -CAROOT)/rootCA.pem" https://worktrees.localhost:8443/
```

Pour renouveler le certificat, arrêtez le serveur, déplacez `dashboard.crt` et `dashboard.key` hors du dossier de données puis relancez-le. À la désinstallation, retirez le certificat Windows par empreinte et utilisez `mkcert -uninstall` uniquement si aucun autre usage ne dépend de cette autorité.

## Retrait et nettoyage

| Intention | Commande |
|---|---|
| Examiner les revues et les blocages | `arb cleanup` |
| Appliquer aux candidates vérifiées | `arb cleanup --all --apply` |
| Retirer une Linked propre en gardant la branche | `arb remove sujet --confirm sujet` |
| Accepter la perte des changements locaux | `arb destroy sujet --confirm sujet` |
| Lister les références Git obsolètes puis les retirer | `arb prune` puis `arb prune --apply` |

Installez et authentifiez `gh` ou `glab` pour les revues. Le nettoyage collectif nécessite une revue fusionnée au même commit, sans changement local, commit non publié, réservation ou verrou. Il retire aussi la branche locale. Une revue ouverte ou fermée sans fusion exige un examen individuel.

Avant un retrait individuel, vérifiez les sessions, l’état distant, les fichiers ignorés et les volumes. Les recettes de nettoyage peuvent supprimer les ressources associées. Appelez la commande sans confirmation pour examiner les risques. Pour un HEAD détaché, confirmez le chemin. Seul `--delete-branch` demande aussi la suppression de la branche locale lors de `destroy`. La branche distante est préservée. Les preuves sont archivées par défaut sous `~/.local/share/arboretum/archives`.

## Migrer depuis la 0.2.0

1. Arrêtez le dashboard et les opérations en cours. Conservez l’ancien binaire. Sauvegardez les dossiers `arboretum` de `XDG_CONFIG_HOME` et `XDG_DATA_HOME` (par défaut `~/.config` et `~/.local/share`), y compris SQLite et les archives. Sauvegardez séparément les données des applications.
2. Installez la CLI 0.3.0. Vérifiez `arb list` et lancez `arb config migrate` avant de retirer les anciennes clés `git.max_worktrees` des dépôts. Cette commande reprend les limites positives des projets visibles en l’absence de préférence personnelle. Contrôlez `arb config show --project CHEMIN --overrides`.
3. Révisez les scripts utilisant `prune`, désormais réservé aux références Git, et `create`, désormais sans démarrage implicite. Remplacez `--no-start` par `--prepare`. Les anciennes empreintes ne donnent aucune autorisation durable. Examinez chaque projet avant de l’autoriser.
4. Vérifiez les worktrees, réservations, profils et archives avant toute suppression. Pour revenir en arrière, arrêtez le serveur, conservez une copie des nouvelles données puis restaurez les dossiers sauvegardés, la configuration des dépôts et le binaire 0.2.0. Réconciliez les changements Git intervenus entre-temps. Restaurer SQLite ne restaure aucun fichier supprimé.

## Agents et développement

Consultez le [plugin](plugins/arboretum/README.md), les [décisions](docs/README.md) et les [parcours de vérification](.agents/skills/verify-arboretum/SKILL.md). Avant une contribution, lancez `make test`, `go vet ./...`, `go test -race ./...` et `make build`. Produisez les archives Linux avec `bash scripts/package.sh`.

Licence MIT. Le kit de démonstration vient du plugin de vérification 0.1.0 d’[AI Tooling](https://gitlab.com/GregoireGiraud/ai-tooling).
