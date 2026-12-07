#!/usr/bin/env bash
# Run only on a disposable host or in the CI container.
set -euo pipefail

test "${GITHUB_ACTIONS:-}" = true
case "${1:-}" in
  ubuntu)
    test "$(uname -s)" = Linux
    test "$(uname -m)" = x86_64
    . /etc/os-release
    test "$ID:$VERSION_ID" = ubuntu:24.04
    printf '%s\n' "$PRETTY_NAME"
    url=https://getoutfit.dev/profiles/dev.sh
    profile=dev
    bundle=outfit-profiles_v0.1.0-alpha.2.tar.gz
    bundle_sha=f1e92263e7f36846bedfad2082414ed0b2b25d24b03b7a05007af2226eb7fe67
    export PATH="$HOME/.local/bin:$PATH"
    ;;
  macos)
    test "$(uname -s)" = Darwin
    test "$(uname -m)" = arm64
    sw_vers
    url=https://johnhenning.dev/tools/outfit/profiles/mac/dev.sh
    profile=john-mac-dev
    bundle=outfit-personal_v0.1.0-alpha.3.tar.gz
    bundle_sha=f821d975baf906df825f43a5cd0f954dc1d958be9d1a998821d7d919150ed586
    export PATH="/opt/homebrew/bin:$HOME/.local/bin:$HOME/.cargo/bin:$PATH"
    ;;
  *) echo "Expected ubuntu or macos" >&2; exit 2 ;;
esac

root="${RUNNER_TEMP:?}/outfit-rebuild"
mkdir -p "$root/evidence"
curl -fsSL --retry 3 --proto '=https' "$url" -o "$root/bootstrap.sh"
grep -F 'Outfit v0.1.0-alpha.3.' "$root/bootstrap.sh"
grep -F "$bundle" "$root/bootstrap.sh" > /dev/null
grep -F "$bundle_sha" "$root/bootstrap.sh" > /dev/null

printf 'Profile %s, bundle %s, SHA-256 %s\n' "$profile" "$bundle" "$bundle_sha"
uname -m
sh "$root/bootstrap.sh" --dry-run --json --state-dir "$root/preview" > "$root/evidence/plan.json"
test ! -e "$root/preview"

for pass in first rerun; do
  echo "::group::$pass application"
  result=0
  sh "$root/bootstrap.sh" --yes --state-dir "$root/$pass" || result=$?
  printf '%s\n' "$result" > "$root/evidence/$pass-exit.txt"
  for journal in "$root/$pass/runs"/run-*.json; do
    if [ -f "$journal" ]; then
      cp "$journal" "$root/evidence/$pass-journal.json"
    fi
  done
  echo "::endgroup::"
done

python3 - "$root/evidence" "$profile" <<'PY'
import collections
import json
import pathlib
import sys

root = pathlib.Path(sys.argv[1])
plan = json.loads((root / "plan.json").read_text())
assert plan["config"]["profile"] == sys.argv[2], plan["config"]
planned_ids = [action["id"] for action in plan["actions"]]
assert planned_ids, "Expected a nonempty plan"
print("Plan notes:", plan.get("notes", []))
errors = []
for run in ("first", "rerun"):
    exit_code = int((root / f"{run}-exit.txt").read_text())
    journal_path = root / f"{run}-journal.json"
    if not journal_path.exists():
        errors.append(f"{run}: exit {exit_code}, no execution journal")
        continue
    journal = json.loads(journal_path.read_text())
    results = journal["results"]
    print(f"{run}: exit {exit_code}, {dict(collections.Counter(r['status'] for r in results))}")
    for result in results:
        if result["status"] in ("failed", "skipped", "manual"):
            print(f"  {result['status']}: {result['action_id']} — {result.get('message', '')}")
    if exit_code or [r["action_id"] for r in results] != planned_ids or journal["plan"] != plan:
        errors.append(f"{run}: application failed or diverged from preview")
    if any(r["status"] not in ("installed", "already-present", "manual") for r in results):
        errors.append(f"{run}: failed or blocked actions")
    if run == "rerun" and any(r["status"] == "installed" for r in results):
        errors.append("rerun applied new installs")
if errors:
    sys.exit("\n".join(errors))
PY

for tool in git curl gh uv jq rg node ruff pre-commit; do
  "$tool" --version
done
tmux -V
if command -v fd > /dev/null; then fd --version; else fdfind --version; fi
if [ "$1" = macos ]; then
  pnpm --version
  nvim --version | sed -n '1p'
fi
