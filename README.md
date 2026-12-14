# Arboretum

Inspect Git worktrees across local projects. Early development build for Linux and WSL2.

With Git and Go 1.27.5 installed, run

```sh
make build
WT_ROOTS="$HOME/www:$HOME/src" ./bin/arb list
./bin/arb list --json
```

Each root may be a repository or a directory containing repositories. Git identifies linked checkouts even outside those roots. Without configuration the current repository or directory is used.

Set persistent roots in ~/.config/arboretum/config.toml. WT_ROOTS takes precedence.

```toml
roots = ["~/www"]
```

Run make test for Go tests. See [.agents/skills/verify-arboretum](.agents/skills/verify-arboretum/SKILL.md) for isolated visual verification.

## WSL2

Build and run inside the Linux distribution. Keep projects on the Linux filesystem. Inventory needs no browser or certificates.

## License

MIT. The demo kit comes from [AI Tooling](https://gitlab.com/GregoireGiraud/ai-tooling) verification 0.1.0.
