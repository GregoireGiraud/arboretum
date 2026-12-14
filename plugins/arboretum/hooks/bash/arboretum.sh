#!/usr/bin/env bash
# Read local metadata only. Never invoke project recipes from a session hook.
python3 -c '
import json, os, pathlib, subprocess, sys
try:
    cwd = json.load(sys.stdin).get("cwd") or os.getcwd()
    common = subprocess.check_output(["git","-C",cwd,"rev-parse","--path-format=absolute","--git-common-dir"], timeout=.35, text=True, stderr=subprocess.DEVNULL)
    enabled = (pathlib.Path(common.strip()).parent / "arboretum.toml").is_file()
except (OSError,ValueError,TypeError,AttributeError,subprocess.SubprocessError):
    enabled = False
result = {"continue":True}
if enabled:
    msg = "[arboretum] Use the arboretum skill. Run arb check and arb advise before choosing a checkout."
    result = {"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":msg}}
    if "--codex" not in sys.argv:
        result["additionalContext"] = msg
print(json.dumps(result))
' "$@"
