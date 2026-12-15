#!/usr/bin/env bash
# Read local metadata only. Never invoke project recipes from a session hook.
python3 -c '
import json, os, pathlib, shutil, subprocess, sys, time
deadline = time.monotonic() + 1.5
try:
    cwd = json.load(sys.stdin).get("cwd") or os.getcwd()
    common, gitdir = subprocess.check_output(
        ["git","-C",cwd,"rev-parse","--path-format=absolute","--git-common-dir","--absolute-git-dir"],
        timeout=.35, text=True, stderr=subprocess.DEVNULL).splitlines()
    enabled = bool(common and gitdir)
except (OSError,ValueError,TypeError,AttributeError,subprocess.SubprocessError):
    enabled = False
result = {"continue":True}
if enabled:
    binary = shutil.which("arb")
    version = "arb missing from PATH. Install the CLI using the plugin README."
    summary = "Run arb check and arb advise before choosing a checkout."
    if binary:
        version = "arb found, version unavailable."
        try:
            output = subprocess.check_output([binary, "--version"], cwd=cwd,
                timeout=.35, text=True, stderr=subprocess.DEVNULL).strip()
            if output:
                version = output.splitlines()[0][:100]
        except (OSError,ValueError,subprocess.SubprocessError):
            pass
        try:
            summary = subprocess.check_output([binary, "context"], cwd=cwd,
                timeout=max(.01,deadline-time.monotonic()), text=True, stderr=subprocess.DEVNULL).strip()
            if not summary:
                print(json.dumps(result))
                sys.exit(0)
        except (OSError,ValueError,subprocess.SubprocessError):
            pass
    msg = "[arboretum] " + version + " Use arboretum-worktrees:worktrees. " + summary
    result = {"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":msg}}
    if "--codex" not in sys.argv:
        result["additionalContext"] = msg
print(json.dumps(result))
' "$@"
