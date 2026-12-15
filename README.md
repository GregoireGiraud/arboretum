# Arboretum

Manage Git worktrees across local projects from Linux or WSL2. The CLI works independently of the optional HTTPS dashboard. Git alone is enough for basic inventory and checkout management.

> La [conception de la 0.3.0](docs/README.md) détaille les changements prévus. Les commandes ci-dessous décrivent la version 0.2.0.

## Installer Arboretum

Sous Linux ou WSL2, installez Git 2.36 ou ultérieur et GitHub CLI. Sous Ubuntu 22.04, utilisez `ppa:git-core/ppa`. Dans un dossier vide, remplacez `amd64` par `arm64` si nécessaire.

```sh
gh release download -R GregoireGiraud/arboretum -p 'arboretum-*-linux-amd64.tar.gz' -p SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS && tar -xzf arboretum-*-linux-amd64.tar.gz arb && install -Dm755 arb ~/.local/bin/arb
```

Pour vérifier également la provenance avant extraction, exécutez `gh attestation verify arboretum-*.tar.gz -R GregoireGiraud/arboretum` entre les deux commandes.

Ajoutez `export PATH="$HOME/.local/bin:$PATH"` au profil du shell et redémarrez votre éditeur. Vérifiez avec `arb --version` et `arb doctor`. Pour mettre à jour, lancez `arb dashboard stop`, répétez l’installation dans un nouveau dossier vide et relancez `arb dashboard`. Conservez la base SQLite et les archives.

La CLI et le tableau de bord trient les projets par nombre total de worktrees décroissant, puis par nom. À l’ouverture, le tableau de bord affiche les worktrees en cours d’exécution (Running) ou tous les worktrees (All) si aucun ne tourne. Les worktrees gérés en état `running` sont cochés. L’actualisation efface la sélection.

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

## Discover projects

```toml
# ~/.config/arboretum/config.toml
roots = ["~/www", "~/src"]
worktree_home = "~/worktrees"

[reservation]
duration = "20m"

[dashboard]
port = 8443
```

WT_ROOTS (colon-separated) and WT_HOME override these settings. A root is a checkout or a directory of repositories. With no roots set, run inside a repository or at its parent. Git locates linked checkouts even outside the roots. Existing checkouts are visible but never adopted. Only Arboretum-created Linked checkouts can be managed. Primary means the original checkout, irrespective of branch.

```sh
arb list --json
arb check
arb advise
arb create feature/search --project cedar --from main --git-only
arb status --json
arb reserve feature/search --agent editor-1 --duration 15m
arb release feature/search --agent editor-1
arb remove feature/search --confirm feature/search
```

Use a full checkout path when branches are ambiguous. A reservation lasts at most twenty minutes. Repeat reserve with the same agent to renew. Pass --agent on operations during the lease. Only the matching --agent may release an active reservation. A human can use arb release BRANCH --force or confirm the override in the dashboard. Releasing it does not kill processes or bypass operation locks. Agent names are cooperative identifiers. Activity is estimated from Git's HEAD reflog.

## Enable environment profiles

Add arboretum.toml to the primary project. No global limit applies. Three simultaneous managed checkouts are a reasonable starting point for a Docker project.

```toml
[git]
base = "origin/main"
max_worktrees = 3

[web]
primary_url = "https://cedar.local"

[environment]
default_profile = "qa"

[profiles.qa]

[profiles.web]
depends_on = ["qa"]

[archive]
paths = [".verify/evidence"]
```

Run `arb trust` from the primary checkout to review the project fingerprint. Once approved, equivalent linked recipes inherit this approval. A checkout with different recipes requires separate approval. By default creation prepares and starts the configured default profile. Use --no-start for preparation only or --git-only for a checkout without recipes. If approval or setup fails, keep the checkout and retry with up.

```sh
arb create review --git-only
arb trust review
# Review the primary and linked execution files before repeating the
# trust command with --approve and the displayed fingerprint.
arb up review --profile web
arb open review
arb down review --profile web
arb down review
```

Make runs in the Primary. Provide arb-bootstrap and arb-clean for the environment and arb-up, arb-down and arb-status for each profile. Supply explicit argument arrays for up, down and status in a profile to replace Make. No shell interpolation is provided. Recipes receive ARB_PRIMARY, ARB_PATH, ARB_ID, ARB_HOST, ARB_PROJECT, ARB_BRANCH and ARB_PROFILE. Make recipes must verify the target and isolate all resources. Make startup and shutdown idempotent. Return only JSON from status, for example

```json
{"state":"running","url":"https://review.cedar.localhost:32781/","memory_bytes":100000000}
```

Report stopped when inactive. Missing probes yield unknown. Docker statistics use the dev.arboretum.id label or the Compose working directory. Projects own TLS and readiness checks for their previews. A preview URL is HTTPS on a `.localhost` host. Plain `http://localhost:PORT/` or `http://127.0.0.1:PORT/` is also accepted, for applications whose OAuth provider only allows loopback redirects on any port over HTTP (RFC 8252, section 7.3).

Only approve projects and branches you trust. Recipes run as your user, including status probes. Approval checks known configuration files, Makefiles, .mk and shell scripts, Compose files, Dockerfiles, and .make/, scripts/ and docker/ folders at any depth of both checkouts, tracked or ignored. vendor/ and node_modules/ are skipped. Review a newly generated override after bootstrap and approve its fingerprint before retrying up. Runtime caches and evidence outside these paths do not require approval. This check cannot cover arbitrary code loaded transitively. Arboretum does not sandbox project code.

## Dashboard and WSL2

Run in the Linux distribution. Install mkcert, libnss3-tools, and wslu for wslview. Use xdg-open on desktop Linux. Keep your projects in the Linux filesystem.

1. Run mkcert -install in Linux. Locate the certificate with mkcert -CAROOT.
2. Copy only rootCA.pem to Windows as arboretum-root.cer. Never share rootCA-key.pem. Verify the certificate fingerprint on both sides.
3. In Windows PowerShell, import your own CA for the current user with the command below. Note its thumbprint for removal. Trusting this CA allows it to issue certificates for any hostname.
4. Restart the browser and run arb dashboard in WSL. The first launch issues a leaf certificate for worktrees.localhost. Normal WSL localhost forwarding must be enabled.

```powershell
Import-Certificate -FilePath .\arboretum-root.cer -CertStoreLocation Cert:\CurrentUser\Root
```

The dashboard listens on IPv4 loopback. A one-use sign-in link expires after one minute. Use arb dashboard again for another browser. Do not share links. Refresh manually to rediscover state. Closing a tab leaves accepted operations running. Use arb dashboard status and arb dashboard stop. Stopping waits for running requests and invalidates browser sessions without stopping project servers.

If the page fails to load, check the configured port and dashboard.log in the data directory. Test TLS independently of name resolution with

```sh
curl --resolve worktrees.localhost:8443:127.0.0.1 --cacert "$(mkcert -CAROOT)/rootCA.pem" https://worktrees.localhost:8443/
```

A 403 is expected without a session. For renewal stop the server, move dashboard.crt and dashboard.key out of the data directory and start again. To uninstall, stop the server, remove the binary and remove the matching Windows certificate by thumbprint only if no other projects depend on it. Run mkcert -uninstall in Linux only if the CA is no longer needed.

## Cleanup

Review arb prune before using arb prune BRANCH --apply or arb prune --all --apply. Install and authenticate gh or glab for the corresponding forge. Unavailable reviews remain unverified. A clean checkout at the exact source SHA of a merged **or closed, unmerged** review can be eligible. Pruning deletes the local branch, checkout and managed resources. It never deletes a remote branch. The dashboard offers individual and bulk confirmation. Select one managed row or open its details and choose **Delete worktree** to remove it even without an eligible review. Confirm that sessions are stopped and type the exact branch name. Prune lists blocked checkouts and only removes eligible ones. Stop external sessions yourself before confirming.

arb remove BRANCH --confirm BRANCH keeps the local branch. Evidence directories are archived before removal under the data directory, normally ~/.local/share/arboretum/archives. Keep other valuable files elsewhere. Ignored files and application volumes may be lost.

## Development

Run make test, go vet ./... and go test -race ./... before submitting changes. Build Linux archives using bash scripts/package.sh. See [visual verification](.agents/skills/verify-arboretum/SKILL.md) for the isolated CLI recording. Node and Playwright are development tools only.

MIT. The demo kit comes from [AI Tooling](https://gitlab.com/GregoireGiraud/ai-tooling) verification 0.1.0.

## Recorded examples

[Watch the CLI and dashboard recordings in PR #1](https://github.com/GregoireGiraud/arboretum/pull/1)

![Linked checkout details](docs/demo/dashboard.png)

## Agent plugin

Choose your client. If the AI Tooling marketplace is already registered, skip the first command in its pair. The catalog must include Arboretum ([AI Tooling !56](https://gitlab.com/GregoireGiraud/ai-tooling/-/merge_requests/56)).

```sh
# Codex
codex plugin marketplace add https://gitlab.com/GregoireGiraud/ai-tooling.git
codex plugin add arboretum@ai-tooling

# Claude Code
claude plugin marketplace add https://gitlab.com/GregoireGiraud/ai-tooling.git
claude plugin install arboretum@ai-tooling

# Copilot
copilot plugin marketplace add https://gitlab.com/GregoireGiraud/ai-tooling.git
copilot plugin install arboretum@ai-tooling
```

Start a new session in a repository with `arboretum.toml`. The hook reports the CLI version and checkout availability. If it reports a missing binary, check `command -v arb` inside the agent environment. Use the arboretum-setup skill to onboard a project.

The optional [Arboretum plugin](plugins/arboretum/README.md) provides project setup and worktree guidance. Install the CLI independently.
