# Arboretum plugin

**Version: 0.1.0** · MIT

Install the plugin from AI Tooling as `arboretum@ai-tooling`. Install the matching
`arb` binary separately and run `arb doctor`. The session reminder requires
Bash, Python 3 and Git. On adopted checkouts it calls `arb context` for local
Git activity and read-only reservation data. A missing, failing or slow CLI
falls back to a reminder within the two-second session budget. Historical
Linked checkouts retain their existing Make hook.

| Component | Purpose |
| --- | --- |
| [arboretum](skills/arboretum/SKILL.md) | Choose and reserve a checkout, operate profiles and preserve evidence |
| [arboretum-setup](skills/arboretum-setup/SKILL.md) | Configure a project and prove isolation |
| SessionStart | Detect projects with arboretum.toml in the Primary |

## Install the CLI

Install Git 2.36 or later, GNU Make and Go 1.27.5 or later inside Linux or WSL2. On Ubuntu 22.04, take Git from `ppa:git-core/ppa`. Until the first release, build `main` in a fresh directory.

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

Persist the export in your shell profile and restart your editor or agent in that environment. To update, stop any running dashboard with `arb dashboard stop`, run `git pull --ff-only` in the source checkout, rebuild and repeat the install command. Reopen with `arb dashboard`.

## Install the plugin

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

Existing Make-only projects can keep the legacy worktrees plugin until they migrate.
