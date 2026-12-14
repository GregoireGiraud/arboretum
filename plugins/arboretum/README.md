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

Existing Make-only projects can keep the legacy worktrees plugin until they migrate.
