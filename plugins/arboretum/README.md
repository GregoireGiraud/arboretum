# Arboretum plugin

**Version: 0.1.0** · MIT

Install the plugin from AI Tooling as `arboretum@ai-tooling`. Install the matching
`arb` binary separately and run `arb doctor`. The session reminder requires
Bash, Python 3 and Git. It only reads local Git metadata in the current repository.

| Component | Purpose |
| --- | --- |
| [arboretum](skills/arboretum/SKILL.md) | Choose and reserve a checkout, operate profiles and preserve evidence |
| [arboretum-setup](skills/arboretum-setup/SKILL.md) | Configure a project and prove isolation |
| SessionStart | Detect projects with arboretum.toml in the Primary |

Existing Make-only projects can keep the legacy worktrees plugin until they migrate.
