#!/usr/bin/env bash
set -euo pipefail

# Non-mutating, reproducible benchmark harness for all Framework Implementations.
# Measures:
#   - env:     host hardware, OS, toolchain versions, commit SHA, UTC date
#   - loc:     source lines of code (Domain, UI/Styling, Entry/CLI, Tests, Total)
#   - deps:    direct and transitive dependency counts from lockfiles / metadata
#   - build:   cold and incremental release build times + release binary sizes
#              (built entirely in temporary directories; never mutates the repo)
#   - runtime: live macOS time-to-first-window, steady-state RSS (including new
#              WebKit XPC helpers for WebView apps), and idle CPU%
#
# Usage:
#   scripts/benchmark-frameworks.sh [--section all|env|loc|deps|build|runtime] [--app <name>]

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DESKTOP_RUST_APPS=(egui iced dioxus gpui slint)
DESKTOP_APPS=(egui iced dioxus gpui slint wails gio gogpu)
ALL_APPS=(egui iced dioxus gpui slint wails gio gogpu bubbletea avalonia)
BUILD_APPS=(egui iced dioxus gpui slint wails gio gogpu bubbletea)

SECTION="all"
FILTER_APP=""
TMP_ROOT=""
ACTIVE_PID=""
ACTIVE_PID_FILE=""

usage() {
  cat <<'EOF'
Usage: scripts/benchmark-frameworks.sh [options]

Options:
  --section <name>  Run one section: all, env, loc, deps, build, runtime (default: all)
  --app <name>      Restrict loc/deps/build/runtime output to a single app directory
  -h, --help        Show this help text

This script is strictly non-mutating: all builds and incremental touch tests
execute inside a temporary directory cleaned up on exit.
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --section)
      SECTION="${2:-}"
      shift 2
      ;;
    --app)
      FILTER_APP="${2:-}"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

case "$SECTION" in
  all|env|loc|deps|build|runtime) ;;
  *)
    echo "Invalid --section: $SECTION" >&2
    exit 2
    ;;
esac

if [ -n "$FILTER_APP" ]; then
  found=0
  for a in "${ALL_APPS[@]}"; do
    if [ "$a" = "$FILTER_APP" ]; then
      found=1
      break
    fi
  done
  if [ "$found" -ne 1 ]; then
    echo "Unknown --app: $FILTER_APP (expected one of: ${ALL_APPS[*]})" >&2
    exit 2
  fi
fi

should_run_app() {
  local app="$1"
  [ -z "$FILTER_APP" ] || [ "$FILTER_APP" = "$app" ]
}

is_rust_app() {
  local app="$1"
  for a in "${DESKTOP_RUST_APPS[@]}"; do
    [ "$a" = "$app" ] && return 0
  done
  return 1
}

is_webview_app() {
  local app="$1"
  [ "$app" = "wails" ] || [ "$app" = "dioxus" ]
}

go_build_flags_for_app() {
  local app="$1"
  GO_BUILD_FLAGS=(-mod=readonly)
  if [ "$app" = "wails" ]; then
    # Match wails/build/darwin/Taskfile.yml production build flags.
    GO_BUILD_FLAGS+=(-tags production -trimpath -buildvcs=false)
  fi
  GO_BUILD_FLAGS+=("-ldflags=-s -w")
}

terminate_pid() {
  local pid="$1"
  [ -z "$pid" ] && return 0
  if kill -0 "$pid" 2>/dev/null; then
    kill -TERM "$pid" 2>/dev/null || true
    for _ in $(seq 1 20); do
      kill -0 "$pid" 2>/dev/null || return 0
      sleep 0.1
    done
    kill -KILL "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
}

cleanup() {
  local rc=$?
  set +e
  local active="$ACTIVE_PID"
  local file_pid=""
  if [ -n "$ACTIVE_PID_FILE" ] && [ -f "$ACTIVE_PID_FILE" ]; then
    file_pid="$(cat "$ACTIVE_PID_FILE" 2>/dev/null || true)"
  fi
  if [ -n "$active" ]; then
    terminate_pid "$active"
    ACTIVE_PID=""
  fi
  if [ -n "$file_pid" ] && [ "$file_pid" != "$active" ]; then
    terminate_pid "$file_pid"
  fi
  ACTIVE_PID_FILE=""
  if [ -n "$TMP_ROOT" ] && [ -d "$TMP_ROOT" ]; then
    rm -rf "$TMP_ROOT"
    TMP_ROOT=""
  fi
  return "$rc"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

ensure_tmp_root() {
  if [ -z "$TMP_ROOT" ]; then
    TMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/mortgage-bench.XXXXXX")"
  fi
}

ensure_wails_frontend_dist() {
  if [ ! -d "$ROOT_DIR/wails/frontend/dist" ] || [ ! -f "$ROOT_DIR/wails/frontend/dist/index.html" ]; then
    echo "Error: wails/frontend/dist is missing. Run 'mise run setup:wails-frontend' first." >&2
    exit 1
  fi
}

time_cmd() {
  local cwd="$1"
  shift
  python3 - "$cwd" "$@" <<'PY'
import subprocess, sys, time
cwd = sys.argv[1]
cmd = sys.argv[2:]
t0 = time.clock_gettime(time.CLOCK_MONOTONIC)
proc = subprocess.run(
    cmd,
    cwd=cwd,
    stdout=subprocess.DEVNULL,
    stderr=subprocess.DEVNULL,
)
t1 = time.clock_gettime(time.CLOCK_MONOTONIC)
if proc.returncode != 0:
    sys.exit(proc.returncode)
print(f"{t1 - t0:.2f}")
PY
}

# A PATH shim or runtime-only installation may exist without a usable SDK.
DOTNET=""
DOTNET_VERSION=""
if [ "$SECTION" = env ] || [ "$SECTION" = all ] ||
   { should_run_app avalonia && [[ "$SECTION" = build || "$SECTION" = runtime ]]; }; then
  if DOTNET_VERSION="$(dotnet --version 2>/dev/null)"; then
    DOTNET="$(command -v dotnet)"
  elif [ -f "$ROOT_DIR/avalonia/mise.toml" ] &&
       DOTNET_VERSION="$(MISE_AUTO_INSTALL=false mise exec -C "$ROOT_DIR/avalonia" -- dotnet --version 2>/dev/null)"; then
    # Resolve once so mise does not change the working directory during publish.
    DOTNET="$(MISE_AUTO_INSTALL=false mise exec -C "$ROOT_DIR/avalonia" -- which dotnet)"
  else
    DOTNET=""
    DOTNET_VERSION=""
  fi
fi

run_env_section() {
  echo "## Environment"
  echo ""
  local os_name os_ver os_build cpu cores mem_gib kernel commit_sha run_date go_ver rust_ver cargo_ver node_ver pnpm_ver swift_ver dotnet_ver shellcheck_ver
  os_name="$(sw_vers -productName 2>/dev/null || uname -s)"
  os_ver="$(sw_vers -productVersion 2>/dev/null || uname -r)"
  os_build="$(sw_vers -buildVersion 2>/dev/null || echo "N/A")"
  kernel="$(uname -srm)"
  cpu="$(sysctl -n machdep.cpu.brand_string 2>/dev/null || echo "N/A")"
  cores="$(sysctl -n hw.ncpu 2>/dev/null || echo "N/A")"
  mem_gib="$(python3 -c 'import subprocess
try:
    b = int(subprocess.check_output(["sysctl", "-n", "hw.memsize"]).strip())
    print(f"{b / (1024**3):.0f} GiB")
except Exception:
    print("N/A")')"
  commit_sha="$(git -C "$ROOT_DIR" rev-parse HEAD)"
  run_date="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
  go_ver="$(go version 2>/dev/null || echo "N/A")"
  rust_ver="$(rustc --version 2>/dev/null || echo "N/A")"
  cargo_ver="$(cargo --version 2>/dev/null || echo "N/A")"
  node_ver="$(node --version 2>/dev/null || echo "N/A")"
  pnpm_ver="$(pnpm --version 2>/dev/null || echo "N/A")"
  swift_ver="$(swift --version 2>/dev/null | head -n 1 || echo "N/A")"
  dotnet_ver="${DOTNET_VERSION:-N/A — no local .NET SDK}"
  if command -v shellcheck >/dev/null 2>&1; then
    shellcheck_ver="$(shellcheck --version | sed -n '2p')"
  else
    shellcheck_ver="Not installed"
  fi

  echo "| Field | Value |"
  echo "| :--- | :--- |"
  echo "| Date (UTC) | \`$run_date\` |"
  echo "| Commit SHA | \`$commit_sha\` |"
  echo "| OS | $os_name $os_ver (build $os_build) |"
  echo "| Kernel | \`$kernel\` |"
  echo "| CPU | $cpu ($cores cores) |"
  echo "| Memory | $mem_gib |"
  echo "| Go | \`$go_ver\` |"
  echo "| Rust | \`$rust_ver\` / \`$cargo_ver\` |"
  echo "| Node / pnpm | \`node $node_ver\` / \`pnpm $pnpm_ver\` |"
  echo "| Swift | \`$swift_ver\` |"
  echo "| .NET SDK | $dotnet_ver |"
  echo "| shellcheck | $shellcheck_ver |"
  echo ""
}

run_loc_section() {
  echo "## Source LOC"
  echo ""
  echo "Physical lines (\`wc -l\` semantics) across source files only; excludes \`node_modules\`, \`dist\`, \`target\`, \`bin\`, \`obj\`, lockfiles, generated Wails bindings/build artifacts, and CI/Helm files. Inline Rust \`#[cfg(test)]\` modules and standalone \`#[test]\` functions are separated into the Tests column."
  echo ""
  python3 - "$ROOT_DIR" "$FILTER_APP" <<'PY'
import re, sys
from pathlib import Path

root = Path(sys.argv[1])
filter_app = sys.argv[2]

apps = ["egui", "iced", "dioxus", "gpui", "slint", "wails", "gio", "gogpu", "bubbletea", "avalonia"]
if filter_app:
    apps = [filter_app]

def count_lines(p: Path) -> int:
    data = p.read_text(encoding="utf-8")
    if not data:
        return 0
    return data.count("\n") + (0 if data.endswith("\n") else 1)

def split_rust_tests(p: Path):
    """Split a Rust file into (non_test_lines, test_lines) at the first top-level #[cfg(test)] or #[test]."""
    text = p.read_text(encoding="utf-8")
    lines = text.splitlines()
    for i, line in enumerate(lines):
        if re.match(r"^\s*#\[(?:cfg\(test\)|test)\]\s*$", line):
            return i, len(lines) - i
    return len(lines), 0

def classify_and_count(app: str):
    domain = ui = entry = tests = 0
    app_dir = root / app

    if app in ("egui", "iced", "dioxus", "gpui", "slint"):
        src = app_dir / "src"
        for p in sorted(src.rglob("*")):
            if not p.is_file():
                continue
            rel = p.relative_to(app_dir).as_posix()
            if p.suffix == ".rs":
                main_l, test_l = split_rust_tests(p)
                tests += test_l
                if rel in ("src/calculator.rs", "src/models.rs"):
                    domain += main_l
                elif rel in ("src/cli.rs", "src/main.rs") and app != "dioxus" and app != "slint":
                    entry += main_l
                elif rel == "src/cli.rs":
                    entry += main_l
                else:
                    ui += main_l
            elif p.suffix == ".css":
                ui += count_lines(p)
            elif p.suffix == ".svg":
                ui += count_lines(p)
        if app == "slint":
            br = app_dir / "build.rs"
            if br.is_file():
                entry += count_lines(br)
            ui_dir = app_dir / "ui"
            if ui_dir.is_dir():
                for p in sorted(ui_dir.rglob("*.slint")):
                    ui += count_lines(p)
        tests_dir = app_dir / "tests"
        if tests_dir.is_dir():
            for p in sorted(tests_dir.rglob("*.rs")):
                tests += count_lines(p)

    elif app == "wails":
        for p in sorted(app_dir.glob("*.go")):
            name = p.name
            n = count_lines(p)
            if name.endswith("_test.go"):
                tests += n
            elif name in ("calculator.go", "models.go"):
                domain += n
            elif name == "main.go":
                entry += n
            else:
                ui += n
        fe_src = app_dir / "frontend" / "src"
        for p in sorted(fe_src.rglob("*")):
            if p.is_file() and p.suffix in (".svelte", ".css", ".ts", ".js"):
                ui += count_lines(p)
        idx = app_dir / "frontend" / "index.html"
        if idx.is_file():
            ui += count_lines(idx)

    elif app in ("gio", "gogpu", "bubbletea"):
        for p in sorted(app_dir.glob("*.go")):
            name = p.name
            n = count_lines(p)
            if name.endswith("_test.go"):
                tests += n
            elif name in ("calculator.go", "models.go"):
                domain += n
            else:
                ui += n

    elif app == "avalonia":
        skip_dirs = {"bin", "obj", "Assets"}
        for p in sorted(app_dir.rglob("*")):
            if not p.is_file():
                continue
            parts = set(p.relative_to(app_dir).parts)
            if parts & skip_dirs:
                continue
            if p.suffix not in (".cs", ".axaml"):
                continue
            rel = p.relative_to(app_dir).as_posix()
            n = count_lines(p)
            if rel.startswith("MortgageCalculator.Tests/"):
                tests += n
            elif rel.startswith("Models/"):
                domain += n
            elif rel in ("Program.cs", "ViewLocator.cs", "App.axaml", "App.axaml.cs"):
                entry += n
            else:
                ui += n

    total = domain + ui + entry + tests
    return domain, ui, entry, tests, total

print("| Framework | Domain | UI & Styling | Entry / CLI | Tests | Total | UI Share of Non-Test |")
print("| :--- | ---: | ---: | ---: | ---: | ---: | ---: |")
for app in apps:
    d, u, e, t, tot = classify_and_count(app)
    non_test = d + u + e
    share = (u / non_test * 100.0) if non_test else 0.0
    print(f"| `{app}` | {d} | {u} | {e} | {t} | {tot} | {share:.1f}% |")
PY
  echo ""
}

run_deps_section() {
  echo "## Dependency Counts"
  echo ""
  echo "| Framework | Ecosystem | Direct Runtime | Direct Build/Dev | Transitive | Total Resolved | Notes |"
  echo "| :--- | :--- | ---: | ---: | ---: | ---: | :--- |"

  ensure_tmp_root
  local rust_host=""
  if [ -z "$FILTER_APP" ] || is_rust_app "$FILTER_APP"; then
    rust_host="$(rustc -vV | awk '/^host:/ {print $2}')"
  fi

  for app in "${DESKTOP_RUST_APPS[@]}"; do
    should_run_app "$app" || continue
    local meta_file="$TMP_ROOT/meta_${app}.json"
    (cd "$ROOT_DIR/$app" && cargo metadata --locked --format-version 1 --filter-platform "$rust_host" > "$meta_file" 2>/dev/null)
    python3 - "$app" "$meta_file" "$ROOT_DIR/$app/Cargo.lock" <<'PY'
import json, re, sys
app, meta_path, lock_path = sys.argv[1], sys.argv[2], sys.argv[3]
with open(meta_path, "r", encoding="utf-8") as f:
    data = json.load(f)
root_id = data["resolve"]["root"]
root_pkg = next(p for p in data["packages"] if p["id"] == root_id)
direct_rt = sum(1 for d in root_pkg["dependencies"] if d["kind"] is None)
direct_build = sum(1 for d in root_pkg["dependencies"] if d["kind"] in ("build", "dev"))
host_total = len(data["resolve"]["nodes"]) - 1
host_trans = max(host_total - direct_rt - direct_build, 0)
with open(lock_path, "r", encoding="utf-8") as f:
    lock_pkgs = len(re.findall(r"^\[\[package\]\]$", f.read(), re.M)) - 1
note = f"Host macOS graph (`Cargo.lock` all-target total: {lock_pkgs})"
print(f"| `{app}` | Cargo (Rust) | {direct_rt} | {direct_build} | {host_trans} | {host_total} | {note} |")
PY
  done

  for app in wails gio gogpu bubbletea; do
    should_run_app "$app" || continue
    local go_counts
    go_counts="$(cd "$ROOT_DIR/$app" && go list -mod=readonly -m -f '{{if not .Main}}{{.Indirect}}{{end}}' all | python3 -c '
import sys
direct = indirect = 0
for line in sys.stdin:
    s = line.strip()
    if s == "false":
        direct += 1
    elif s == "true":
        indirect += 1
print(f"{direct} {indirect} {direct + indirect}")
')"
    read -r go_direct go_indirect go_total <<< "$go_counts"
    if [ "$app" = "wails" ]; then
      local fe_counts
      fe_counts="$(python3 - "$ROOT_DIR/wails/frontend" <<'PY'
import json, re, sys
from pathlib import Path
fe = Path(sys.argv[1])
pkg = json.loads((fe / "package.json").read_text(encoding="utf-8"))
dr = len(pkg.get("dependencies", {}))
dd = len(pkg.get("devDependencies", {}))
# Count unique package entries in pnpm-lock.yaml under top-level "packages:"
in_pkgs = False
total_pkgs = 0
for line in (fe / "pnpm-lock.yaml").read_text(encoding="utf-8").splitlines():
    if line == "packages:":
        in_pkgs = True
        continue
    if in_pkgs:
        if line and not line.startswith(" "):
            break
        if re.match(r"^  [^ ]", line) and line.endswith(":"):
            total_pkgs += 1
trans = max(total_pkgs - dr - dd, 0)
print(f"{dr} {dd} {trans} {total_pkgs}")
PY
)"
      read -r fe_dr fe_dd fe_trans fe_total <<< "$fe_counts"
      echo "| \`wails\` (Go) | Go modules | $go_direct | 0 | $go_indirect | $go_total | \`go list -m all\` (macOS CGO for WebKit/AppKit) |"
      echo "| \`wails\` (frontend) | pnpm / npm | $fe_dr | $fe_dd | $fe_trans | $fe_total | \`pnpm-lock.yaml\` packages (build-time; Svelte compiles to static JS/CSS) |"
    elif [ "$app" = "gogpu" ]; then
      echo "| \`gogpu\` | Go modules | $go_direct | 0 | $go_indirect | $go_total | Pure Go (\`CGO_ENABLED=0\` via \`goffi\`) |"
    elif [ "$app" = "gio" ]; then
      echo "| \`gio\` | Go modules | $go_direct | 0 | $go_indirect | $go_total | Uses CGO on macOS for AppKit/Metal/GL |"
    else
      echo "| \`bubbletea\` | Go modules | $go_direct | 0 | $go_indirect | $go_total | Pure Go TUI (zero CGO) |"
    fi
  done

  if should_run_app "avalonia"; then
    python3 - "$ROOT_DIR/avalonia/packages.lock.json" <<'PY'
import json, sys
from pathlib import Path
graphs = json.loads(Path(sys.argv[1]).read_text())["dependencies"]
# RID sections repeat native assets. Count package IDs once across the app lock.
direct = {name for graph in graphs.values() for name, pkg in graph.items() if pkg["type"] == "Direct"}
packages = {name for graph in graphs.values() for name in graph}
transitive = packages - direct
direct.discard("Microsoft.NET.ILLink.Tasks")  # SDK-injected publish tooling
dev = direct & {"Avalonia.Diagnostics"}
print(f"| `avalonia` | NuGet (.NET) | {len(direct - dev)} | {len(dev)} | {len(transitive)} | {len(direct) + len(transitive)} | App lock across RIDs, excluding SDK linker and tests |")
PY
  fi
  echo ""
}

copy_app_for_build() {
  local app="$1"
  local dest="$2"
  rm -rf "$dest"
  mkdir -p "$dest"
  if [ "$app" = "wails" ]; then
    # Exclude node_modules and .task; keep prebuilt frontend/dist embedded by Go.
    rsync -a --exclude node_modules --exclude .task --exclude bin "$ROOT_DIR/$app/" "$dest/"
  else
    rsync -a --exclude target --exclude bin --exclude obj "$ROOT_DIR/$app/" "$dest/"
  fi
}

touch_ui_file() {
  local app="$1"
  local app_copy="$2"
  case "$app" in
    egui)      printf "\n// bench touch\n" >> "$app_copy/src/gui.rs" ;;
    iced)      printf "\n// bench touch\n" >> "$app_copy/src/gui.rs" ;;
    dioxus)    printf "\n// bench touch\n" >> "$app_copy/src/main.rs" ;;
    gpui)      printf "\n// bench touch\n" >> "$app_copy/src/gui.rs" ;;
    slint)     printf "\n// bench touch\n" >> "$app_copy/ui/mortgage_calculator.slint" ;;
    wails)     printf "\n// bench touch\n" >> "$app_copy/main.go" ;;
    gio)       printf "\n// bench touch\n" >> "$app_copy/main.go" ;;
    gogpu)     printf "\n// bench touch\n" >> "$app_copy/ui.go" ;;
    avalonia)  printf "\n// bench touch\n" >> "$app_copy/Views/MainWindow.axaml.cs" ;;
    bubbletea) printf "\n// bench touch\n" >> "$app_copy/main.go" ;;
  esac
}

find_rust_binary() {
  local app="$1"
  local target_dir="$2"
  local bin_name
  bin_name="$(cd "$ROOT_DIR/$app" && cargo metadata --locked --format-version 1 --no-deps | python3 -c '
import json, sys
d = json.load(sys.stdin)
for t in d["packages"][0]["targets"]:
    if "bin" in t["kind"]:
        print(t["name"])
        break
')"
  echo "$target_dir/release/$bin_name"
}

publish_avalonia() {
  local src="$TMP_ROOT/avalonia-src" rid
  case "$(uname -sm)" in
    "Darwin arm64") rid=osx-arm64 ;;
    "Darwin x86_64") rid=osx-x64 ;;
    *) echo "Avalonia benchmark requires macOS arm64 or x64" >&2; return 1 ;;
  esac
  local -a publish=("$DOTNET" publish MortgageCalculator.csproj -c Release -r "$rid"
                    -p:PublishSingleFile=true --no-restore)
  local -a standalone=("${publish[@]}" --self-contained true -o "$TMP_ROOT/standalone")
  copy_app_for_build avalonia "$src"
  # Restore all declared RIDs to match the committed lock, then publish for this host.
  local cold inc
  cold="$(time_cmd "$src" bash -c '"$1" restore MortgageCalculator.csproj --locked-mode && exec "$@"' _ "${standalone[@]}")"
  [ "$1" = build ] || return 0

  touch_ui_file avalonia "$src"
  inc="$(time_cmd "$src" "${standalone[@]}")"
  (cd "$src" && "${publish[@]}" --self-contained false -o "$TMP_ROOT/dependent" >/dev/null)
  python3 - "$TMP_ROOT" "$cold" "$inc" <<'PY'
import sys
from pathlib import Path
root = Path(sys.argv[1])
def payload(directory):
    return sum(p.stat().st_size for p in directory.rglob("*") if p.is_file() and p.suffix != ".pdb")

exe = (root / "standalone" / "MortgageCalculator").stat().st_size
mib = 1024 ** 2
print(f"| `avalonia` | {sys.argv[2]} | {sys.argv[3]} | {exe/mib:.2f} | {exe} | "
      f"Self-contained executable {exe/mib:.2f} MiB, {payload(root / 'standalone')/mib:.2f} MiB with native libraries, "
      f"framework-dependent payload {payload(root / 'dependent')/mib:.2f} MiB (excluding PDBs). Incremental includes single-file host repack |")
PY
}

run_build_section() {
  ensure_tmp_root
  echo "## Build Times & Release Binary Sizes"
  echo ""
  echo "All builds execute inside isolated temporary directories (\`$TMP_ROOT\`) so the repository working tree is never mutated. Each build command is timed inside a single Python process using \`CLOCK_MONOTONIC\`. Rust uses a fresh \`CARGO_TARGET_DIR\` per app (cold = full crate graph, incremental = comment appended to one UI file in the temp copy). Go uses a fresh \`GOCACHE\` per app (cold = full cache miss, incremental = comment appended to one UI/entry file in the temp copy; warm \`GOPATH/pkg/mod\` module cache). Release flags: \`cargo build --locked --release\` (Rust), \`go build -mod=readonly -ldflags=\"-s -w\"\` (Go; plus \`-tags production -trimpath -buildvcs=false\` for \`wails\` matching \`wails/build/darwin/Taskfile.yml\`)."
  echo ""
  echo "| Framework | Cold Release (s) | Incremental (s) | Binary Size (MiB) | Binary Size (Bytes) | Notes |"
  echo "| :--- | ---: | ---: | ---: | ---: | :--- |"

  local builds_dir="$TMP_ROOT/builds"
  local wails_fe_build_s=""
  mkdir -p "$builds_dir"

  for app in "${BUILD_APPS[@]}"; do
    should_run_app "$app" || continue
    local app_copy="$builds_dir/$app-src"
    local cold_s inc_s bin_path bytes mib note=""

    if is_rust_app "$app"; then
      local target_dir="$builds_dir/$app-target"
      copy_app_for_build "$app" "$app_copy"
      cold_s="$(time_cmd "$app_copy" env "CARGO_TARGET_DIR=$target_dir" cargo build --locked --release)"

      touch_ui_file "$app" "$app_copy"
      inc_s="$(time_cmd "$app_copy" env "CARGO_TARGET_DIR=$target_dir" cargo build --locked --release)"

      bin_path="$(find_rust_binary "$app" "$target_dir")"
      bytes="$(stat -f%z "$bin_path")"
      mib="$(python3 -c 'import sys; print(f"{int(sys.argv[1])/(1024*1024):.2f}")' "$bytes")"
      if [ "$app" = "dioxus" ]; then
        note="Links system macOS \`WKWebView\` (not bundled)"
      else
        note="Includes CLI mode"
      fi
    else
      if [ "$app" = "wails" ]; then
        ensure_wails_frontend_dist
      fi
      local go_cache="$builds_dir/$app-gocache"
      local bin_dir="$builds_dir/bin"
      mkdir -p "$go_cache" "$bin_dir"
      bin_path="$bin_dir/$app"
      copy_app_for_build "$app" "$app_copy"

      local -a env_cmd=(env "GOCACHE=$go_cache")
      if [ "$app" = "gogpu" ] || [ "$app" = "bubbletea" ]; then
        env_cmd+=(CGO_ENABLED=0)
      fi
      local -a GO_BUILD_FLAGS=()
      go_build_flags_for_app "$app"

      cold_s="$(time_cmd "$app_copy" "${env_cmd[@]}" go build "${GO_BUILD_FLAGS[@]}" -o "$bin_path" .)"

      touch_ui_file "$app" "$app_copy"
      inc_s="$(time_cmd "$app_copy" "${env_cmd[@]}" go build "${GO_BUILD_FLAGS[@]}" -o "$bin_path" .)"

      if [ "$app" = "wails" ]; then
        if [ ! -d "$ROOT_DIR/wails/frontend/node_modules" ]; then
          echo "Error: wails/frontend/node_modules is missing. Run 'mise run setup:wails-frontend' first." >&2
          exit 1
        fi
        # Isolate node_modules inside TMP_ROOT (APFS COW clone on macOS, fallback to cp -R)
        # so Vite's config loader (.vite-temp) never writes into the repository checkout.
        cp -cR "$ROOT_DIR/wails/frontend/node_modules" "$app_copy/frontend/node_modules" 2>/dev/null \
          || cp -R "$ROOT_DIR/wails/frontend/node_modules" "$app_copy/frontend/node_modules"
        wails_fe_build_s="$(time_cmd "$app_copy/frontend" pnpm exec vite build --mode production --emptyOutDir --outDir "$app_copy/frontend/dist")"
      fi

      bytes="$(stat -f%z "$bin_path")"
      mib="$(python3 -c 'import sys; print(f"{int(sys.argv[1])/(1024*1024):.2f}")' "$bytes")"
      if [ "$app" = "wails" ]; then
        local dist_kb
        dist_kb="$(du -sk "$ROOT_DIR/wails/frontend/dist" | awk '{print $1}')"
        note="\`-tags production\`; backend-only \`main.go\` inc; embeds \`dist/\` (~${dist_kb} KiB); system \`WKWebView\`"
      elif [ "$app" = "gogpu" ]; then
        note="Pure Go (\`CGO_ENABLED=0\`)"
      elif [ "$app" = "bubbletea" ]; then
        note="Pure Go TUI (\`CGO_ENABLED=0\`)"
      else
        note="Uses CGO on macOS for AppKit/Metal"
      fi
    fi

    echo "| \`$app\` | $cold_s | $inc_s | $mib | $bytes | $note |"
  done

  if should_run_app "avalonia"; then
    if [ -n "$DOTNET" ]; then
      publish_avalonia build
    else
      echo "| \`avalonia\` | N/A | N/A | N/A | N/A | N/A — no local .NET SDK |"
    fi
  fi
  echo ""
  if [ -n "$wails_fe_build_s" ]; then
    echo "Wails production frontend rebuild (\`vite build --mode production --outDir <tmp>\`, excluding Go relink): **${wails_fe_build_s} s**. Interactive UI iteration uses \`wails3 dev\` (Vite HMR)."
    echo ""
  fi
}

measure_app_runtime() {
  local app="$1"
  local bin_path="$2"
  local probe_bin="$TMP_ROOT/cgwin_probe"
  local before_wk="$TMP_ROOT/wk_before_${app}.txt"
  local after_wk="$TMP_ROOT/wk_after_${app}.txt"

  if is_webview_app "$app"; then
    # Snapshot pre-existing WebKit XPC helper PIDs (macOS hosts them under launchd, PPID=1).
    ps -axo pid=,comm= | awk '/com\.apple\.WebKit\./ {print $1}' | sort -u > "$before_wk"
  fi

  local probe_out=""
  local app_pid=""
  local ttfw_ms="TIMEOUT"
  ACTIVE_PID_FILE="$TMP_ROOT/active_${app}.pid"
  rm -f "$ACTIVE_PID_FILE"
  if probe_out="$("$probe_bin" "$bin_path" "$ACTIVE_PID_FILE" 2>/dev/null)"; then
    read -r app_pid ttfw_ms <<< "$probe_out"
  else
    read -r app_pid ttfw_ms <<< "$probe_out"
    [ -z "$ttfw_ms" ] && ttfw_ms="TIMEOUT"
  fi
  if [ -z "$app_pid" ] && [ -f "$ACTIVE_PID_FILE" ]; then
    app_pid="$(cat "$ACTIVE_PID_FILE" 2>/dev/null || true)"
  fi
  ACTIVE_PID="$app_pid"

  # Allow initial frame/font/WebView settle before measuring steady-state RSS and idle CPU.
  sleep 3.0

  if [ -z "$app_pid" ] || ! kill -0 "$app_pid" 2>/dev/null; then
    ACTIVE_PID=""
    rm -f "$ACTIVE_PID_FILE"
    ACTIVE_PID_FILE=""
    echo "| \`$app\` | $ttfw_ms | EXITED | EXITED | EXITED | EXITED | Process exited before steady state |"
    return 0
  fi

  local live_wk_pids=()
  if is_webview_app "$app"; then
    ps -axo pid=,comm= | awk '/com\.apple\.WebKit\./ {print $1}' | sort -u > "$after_wk"
    local new_wk_pids=()
    while IFS= read -r wpid; do
      [ -n "$wpid" ] && new_wk_pids+=("$wpid")
    done < <(comm -13 "$before_wk" "$after_wk")

    # Only keep WebKit helper PIDs that are actually alive right now.
    if [ "${#new_wk_pids[@]}" -gt 0 ]; then
      for wpid in "${new_wk_pids[@]}"; do
        if kill -0 "$wpid" 2>/dev/null; then
          live_wk_pids+=("$wpid")
        fi
      done
    fi
  fi

  # Sample CPU time delta over 3.0s idle window for accurate idle CPU%.
  local cpu_sample
  cpu_sample="$(python3 - "$app_pid" "${live_wk_pids[@]+"${live_wk_pids[@]}"}" <<'PY'
import subprocess, sys, time

app_pid = sys.argv[1]
wk_pids = sys.argv[2:]
all_pids = [app_pid] + wk_pids

def read_stats(pids):
    if not pids:
        return {}
    out = subprocess.check_output(
        ["ps", "-o", "pid=,rss=,time=", "-p", ",".join(pids)],
        text=True,
    )
    res = {}
    for line in out.splitlines():
        parts = line.split()
        if len(parts) < 3:
            continue
        pid = parts[0]
        rss_kb = int(parts[1])
        # macOS ps time format: [[DD-]HH:]MM:SS[.cc] or MM:SS.cc
        tstr = parts[2]
        days = 0
        if "-" in tstr:
            dpart, tstr = tstr.split("-", 1)
            days = int(dpart)
        tparts = tstr.split(":")
        secs = 0.0
        if len(tparts) == 3:
            secs = days * 86400 + int(tparts[0]) * 3600 + int(tparts[1]) * 60 + float(tparts[2])
        elif len(tparts) == 2:
            secs = days * 86400 + int(tparts[0]) * 60 + float(tparts[1])
        else:
            secs = float(tparts[0])
        res[pid] = (rss_kb, secs)
    return res

s1 = read_stats(all_pids)
t1 = time.perf_counter()
time.sleep(3.0)
s2 = read_stats(all_pids)
t2 = time.perf_counter()
dt = max(t2 - t1, 0.001)

main_rss_kb = s2.get(app_pid, (0, 0.0))[0]
main_cpu_pct = max(0.0, (s2.get(app_pid, (0, 0.0))[1] - s1.get(app_pid, (0, 0.0))[1]) / dt * 100.0)

wk_rss_kb = 0
wk_cpu_delta = 0.0
wk_alive = 0
for wp in wk_pids:
    if wp in s2:
        wk_alive += 1
        wk_rss_kb += s2[wp][0]
        if wp in s1:
            wk_cpu_delta += max(0.0, s2[wp][1] - s1[wp][1])
wk_cpu_pct = wk_cpu_delta / dt * 100.0

total_rss_mb = (main_rss_kb + wk_rss_kb) / 1024.0
main_rss_mb = main_rss_kb / 1024.0
wk_rss_mb = wk_rss_kb / 1024.0
total_cpu_pct = main_cpu_pct + wk_cpu_pct
print(f"{main_rss_mb:.1f} {wk_rss_mb:.1f} {total_rss_mb:.1f} {main_cpu_pct:.2f} {total_cpu_pct:.2f} {wk_alive}")
PY
)"
  read -r main_rss wk_rss total_rss main_cpu total_cpu wk_count <<< "$cpu_sample"

  terminate_pid "$app_pid"
  ACTIVE_PID=""
  rm -f "$ACTIVE_PID_FILE"
  ACTIVE_PID_FILE=""
  # Brief pause so XPC helpers finish tearing down before the next app launches.
  sleep 0.5

  local wk_col="${wk_rss} (${wk_count})"
  if [ "$wk_count" -eq 0 ]; then
    wk_col="0.0 (0)"
  fi
  local note=""
  if [ "$app" = "wails" ] || [ "$app" = "dioxus" ]; then
    note="Includes newly spawned \`com.apple.WebKit.*\` XPC helpers"
  fi
  echo "| \`$app\` | $ttfw_ms | $main_rss | $wk_col | $total_rss | ${main_cpu}% / ${total_cpu}% | $note |"
}

run_runtime_section() {
  ensure_tmp_root
  echo "## Live macOS Runtime Metrics"
  echo ""
  echo "Measured sequentially on an unlocked macOS desktop from release binaries built into \`$TMP_ROOT\`. Time-to-first-window polls \`CGWindowListCopyWindowInfo\` every 10 ms for an on-screen window >= 100×100 px owned by the launched PID. After a 3.0 s settle, RSS and delta CPU time are sampled over a 3.0 s idle window. Because macOS \`WKWebView\` runs \`com.apple.WebKit.*\` helpers as \`launchd\` XPC services (\`PPID=1\`), the harness snapshots running WebKit PIDs before launch and attributes newly spawned live helpers to the app."
  echo ""
  echo "| Framework | First Window (ms) | Main RSS (MiB) | WebKit Helper RSS (MiB, count) | Total RSS (MiB) | Idle CPU (main / total) | Notes |"
  echo "| :--- | ---: | ---: | ---: | ---: | ---: | :--- |"

  local builds_dir="$TMP_ROOT/runtime-builds"
  mkdir -p "$builds_dir"

  # Compile the Swift launch+window probe once before launching any app.
  # It records t0 immediately before Process.run() and polls CGWindowListCopyWindowInfo
  # inside the same process so spawn/IPC overhead does not distort first-window timing.
  local probe_bin="$TMP_ROOT/cgwin_probe"
  cat > "$TMP_ROOT/cgwin_probe.swift" <<'SWIFT'
import CoreGraphics
import Darwin
import Foundation

private var gLaunching: Int32 = 0
private var gPendingSig: Int32 = 0
private var gTargetPID: pid_t = 0

private func handleTerminationSignal(_ sig: Int32) {
    if gLaunching != 0 {
        gPendingSig = sig
        return
    }
    let pid = gTargetPID
    if pid > 0 {
        _ = Darwin.kill(pid, SIGTERM)
    }
    Darwin._exit(sig == SIGINT ? 130 : 143)
}

guard CommandLine.arguments.count > 2 else {
    exit(2)
}
let appPath = CommandLine.arguments[1]
let pidFilePath = CommandLine.arguments[2]

signal(SIGINT, handleTerminationSignal)
signal(SIGTERM, handleTerminationSignal)

let proc = Process()
proc.executableURL = URL(fileURLWithPath: appPath)
proc.standardOutput = FileHandle.nullDevice
proc.standardError = FileHandle.nullDevice

let t0 = DispatchTime.now().uptimeNanoseconds
gLaunching = 1
do {
    try proc.run()
} catch {
    gLaunching = 0
    if gPendingSig != 0 {
        handleTerminationSignal(gPendingSig)
    }
    fputs("LAUNCH_ERROR\n", stderr)
    exit(2)
}
let targetPID = proc.processIdentifier
gTargetPID = targetPID
try? "\(targetPID)\n".write(toFile: pidFilePath, atomically: true, encoding: .utf8)
gLaunching = 0
if gPendingSig != 0 {
    handleTerminationSignal(gPendingSig)
}

let deadline = t0 + 15_000_000_000
while DispatchTime.now().uptimeNanoseconds < deadline {
    if !proc.isRunning {
        print("\(targetPID) EXITED")
        exit(1)
    }
    if let info = CGWindowListCopyWindowInfo([.optionOnScreenOnly, .excludeDesktopElements], kCGNullWindowID) as? [[String: Any]] {
        for win in info {
            guard let pid = win[kCGWindowOwnerPID as String] as? Int32, pid == targetPID else { continue }
            guard let bounds = win[kCGWindowBounds as String] as? [String: Any],
                  let w = bounds["Width"] as? Double,
                  let h = bounds["Height"] as? Double,
                  w >= 100, h >= 100 else { continue }
            let ms = Double(DispatchTime.now().uptimeNanoseconds - t0) / 1_000_000.0
            print(String(format: "%d %.1f", targetPID, ms))
            exit(0)
        }
    }
    usleep(10_000)
}
print("\(targetPID) TIMEOUT")
exit(1)
SWIFT
  swiftc -O "$TMP_ROOT/cgwin_probe.swift" -o "$probe_bin"

  for app in "${DESKTOP_APPS[@]}"; do
    should_run_app "$app" || continue
    local bin_path=""
    if is_rust_app "$app"; then
      local app_copy="$builds_dir/$app-src"
      local target_dir="$builds_dir/$app-target"
      # Reuse build-section target dir if already built in this invocation.
      if [ -d "$TMP_ROOT/builds/$app-target/release" ]; then
        target_dir="$TMP_ROOT/builds/$app-target"
      else
        copy_app_for_build "$app" "$app_copy"
        (cd "$app_copy" && CARGO_TARGET_DIR="$target_dir" cargo build --locked --release >/dev/null 2>&1)
      fi
      bin_path="$(find_rust_binary "$app" "$target_dir")"
    else
      if [ -x "$TMP_ROOT/builds/bin/$app" ]; then
        bin_path="$TMP_ROOT/builds/bin/$app"
      else
        if [ "$app" = "wails" ]; then
          ensure_wails_frontend_dist
        fi
        local app_copy="$builds_dir/$app-src"
        local go_cache="$builds_dir/$app-gocache"
        mkdir -p "$go_cache" "$builds_dir/bin"
        bin_path="$builds_dir/bin/$app"
        copy_app_for_build "$app" "$app_copy"
        local -a env_cmd=(env "GOCACHE=$go_cache")
        if [ "$app" = "gogpu" ]; then
          env_cmd+=(CGO_ENABLED=0)
        fi
        local -a GO_BUILD_FLAGS=()
        go_build_flags_for_app "$app"
        (cd "$app_copy" && "${env_cmd[@]}" go build "${GO_BUILD_FLAGS[@]}" -o "$bin_path" . >/dev/null 2>&1)
      fi
    fi

    measure_app_runtime "$app" "$bin_path"
  done

  if should_run_app "bubbletea"; then
    echo "| \`bubbletea\` | N/A | N/A | 0.0 (0) | N/A | N/A | TUI app — no GUI window |"
  fi
  if should_run_app "avalonia"; then
    if [ -n "$DOTNET" ]; then
      if [ ! -x "$TMP_ROOT/standalone/MortgageCalculator" ]; then
        publish_avalonia runtime
      fi
      measure_app_runtime avalonia "$TMP_ROOT/standalone/MortgageCalculator"
    else
      echo "| \`avalonia\` | N/A | N/A | N/A | N/A | N/A | N/A — no local .NET SDK |"
    fi
  fi
  echo ""
}

case "$SECTION" in
  env)
    run_env_section
    ;;
  loc)
    run_loc_section
    ;;
  deps)
    run_deps_section
    ;;
  build)
    run_build_section
    ;;
  runtime)
    run_runtime_section
    ;;
  all)
    run_env_section
    run_loc_section
    run_deps_section
    run_build_section
    run_runtime_section
    ;;
esac
