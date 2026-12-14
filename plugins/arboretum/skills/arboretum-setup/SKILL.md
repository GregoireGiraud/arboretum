---
name: arboretum-setup
description: Set up arboretum.toml, profile recipes and review verification for a project adopting Arboretum.
---

# Onboard a repository

Inspect Git topology, build commands, service names, test data, volumes,
ports, workers and current checkout protections. Run arb doctor and arb list.
Git-only use needs no project file. Keep existing workflows during migration.

Recommend a limit of three managed Linked checkouts for service-heavy projects.
Use the actual base branch and omit web if unnecessary.

```toml
[git]
base = "origin/main"
max_worktrees = 3

[environment]
default_profile = "qa"

[profiles.qa]

[profiles.web]
depends_on = ["qa"]

[archive]
paths = [".verify/evidence"]
```

Implement arb-bootstrap and arb-clean plus arb-up, arb-down and arb-status
in the Primary Makefile. Use ARB_PROFILE for selection. Profiles can instead
override up, down and status with argument arrays. Verify ARB_PRIMARY,
ARB_PATH, ARB_ID and Git ownership before changing resources. Use ARB_BRANCH,
ARB_PROJECT and ARB_HOST as data. Isolate ports, networks, volumes, caches,
secrets and fixtures. Publish web only on IPv4 loopback with trusted HTTPS,
or plain http://localhost:PORT when the OAuth provider refuses other redirects.
Make up repeatable and provide explicit reset separately. Emit one JSON
status object with state, optional url and memory_bytes. Check server
identity before reporting a URL. Never share development databases.

Ask the human to inspect and approve the project via arb trust. Prove two
isolated checkouts, independent writes, web restart, QA retention, evidence
survival and unchanged Primary. Document the commands and any missing checks.
Do not remove existing worktrees or disable a legacy workflow during setup.
