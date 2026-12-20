#!/bin/sh
# Jarn v2 Tool-Agnostic Automated Verification Gate (POSIX sh).
# Usage:
#   sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--pre-merge] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]

set -eu

MODE=""
PRE_MERGE=false
SCOPE=""
CHECK_SIZES=false
VERIFY_CMD=""
FAIL=0

while [ $# -gt 0 ]; do
  case "$1" in
    --mode) MODE="${2:-}"; shift 2 ;;
    --pre-merge) PRE_MERGE=true; shift 1 ;;
    --scope) SCOPE="${2:-}"; shift 2 ;;
    --check-sizes) CHECK_SIZES=true; shift 1 ;;
    --cmd) VERIFY_CMD="${2:-}"; shift 2 ;;
    -h|--help)
      echo "Usage: jarn-verify.sh [--mode safe|fast] [--pre-merge] [--scope 'pat1,pat2'] [--check-sizes] [--cmd '<cmd>']"
      exit 0
      ;;
    *) echo "Unknown option: $1" >&2; exit 2 ;;
  esac
done

# Auto-detect mode from AGENTS.md if not provided
if [ -z "$MODE" ] && [ -f "AGENTS.md" ]; then
  # shellcheck disable=SC2016
  if grep -Eq '(Safety )?Profile\*\*: *`fast`' AGENTS.md 2>/dev/null; then
    MODE="fast"
  else
    MODE="safe"
  fi
fi
MODE="${MODE:-safe}"

pass() { echo "[PASS] $1"; }
fail() { echo "[FAIL] $1" >&2; FAIL=1; }

# Extract touched paths from git status --porcelain (including both sides of R/C renames)
extract_porcelain_paths() {
  printf '%s\n' "$1" | while IFS= read -r line; do
    [ -n "$line" ] || continue
    rest="${line#???}"
    case "$rest" in
      *" -> "*)
        orig="${rest%% -> *}"
        dest="${rest#* -> }"
        orig="${orig#\"}" ; orig="${orig%\"}"
        dest="${dest#\"}" ; dest="${dest%\"}"
        printf '%s\n%s\n' "$orig" "$dest"
        ;;
      *)
        rest="${rest#\"}" ; rest="${rest%\"}"
        printf '%s\n' "$rest"
        ;;
    esac
  done
}

BRANCH=""
# 1. Branch isolation gate (safe mode only)
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  BRANCH=$(git branch --show-current 2>/dev/null || echo "")
  DIRTY=$(git status --porcelain 2>/dev/null || echo "")
  if [ "$MODE" = "safe" ] && [ "$BRANCH" = "main" ] && [ -n "$DIRTY" ]; then
    fail "Safe mode: uncommitted edits detected directly on 'main'. Use an isolated branch or worktree."
  else
    pass "Branch gate (mode=${MODE}, branch=${BRANCH:-detached})"
  fi

  TOUCHED_PATHS=$(extract_porcelain_paths "$DIRTY")

  # 2. Expanded secret / key / credential leak gate
  SECRET_LEAKS=$(printf '%s\n' "$TOUCHED_PATHS" | grep -E '(^|/)\.env(\.[^/]+)?$|\.(pem|key|p12|pfx|keystore|kdbx)$|(^|/)(id_rsa|id_ed25519)([^/]*)$|(^|/)(credentials|service-account[^/]*)\.json$' | grep -Ev '\.(example|sample|template)$|\.pub$' || true)
  if [ -n "$SECRET_LEAKS" ]; then
    fail "Secret/key exposure risk: ${SECRET_LEAKS}"
  else
    pass "Secret gate (no .env, key, or credential files touched)"
  fi

  # 3. Whitespace / conflict marker hygiene gate
  if git diff --check >/dev/null 2>&1 && git diff --cached --check >/dev/null 2>&1; then
    pass "Diff hygiene gate (git diff --check)"
  else
    fail "Diff hygiene failed (whitespace errors or conflict markers)"
  fi

  # 4. Rename-aware write-scope enforcement gate (if --scope provided)
  if [ -n "$SCOPE" ] && [ -n "$DIRTY" ]; then
    OUT_OF_SCOPE=""
    for f in $TOUCHED_PATHS; do
      MATCHED=false
      OLD_IFS="$IFS"
      IFS=','
      for pat in $SCOPE; do
        IFS="$OLD_IFS"
        # shellcheck disable=SC2254
        case "$f" in
          $pat) MATCHED=true; break ;;
        esac
      done
      IFS="$OLD_IFS"
      if [ "$MATCHED" != "true" ]; then
        OUT_OF_SCOPE="${OUT_OF_SCOPE} ${f}"
      fi
    done
    if [ -n "$OUT_OF_SCOPE" ]; then
      fail "Out-of-scope edits detected:${OUT_OF_SCOPE} (allowed: ${SCOPE})"
    else
      pass "Write-scope gate (${SCOPE})"
    fi
  fi

  # 5. Zero Root Pollution gate
  ROOT_POLLUTION=$(printf '%s\n' "$TOUCHED_PATHS" | grep -v '/' | grep -E '^(tmp|temp|scratch|repro|mock|debug)[^/]*$|\.log$' || true)
  if [ -n "$ROOT_POLLUTION" ]; then
    fail "Root pollution detected (move throwaways to .scratch/<task>/tmp/): ${ROOT_POLLUTION}"
  else
    pass "Root hygiene gate (no scratch/log files at root)"
  fi
fi

# 6. Pre-merge / main docs/exp/ crystallization gate
if [ "$PRE_MERGE" = "true" ] || { [ "$MODE" = "safe" ] && [ "$BRANCH" = "main" ]; }; then
  if [ -d "docs/exp" ]; then
    OPEN_EXP=$(find docs/exp -maxdepth 1 -type f -name '*.md' 2>/dev/null | tr '\n' ' ' | sed 's/[[:space:]]*$//')
    if [ -n "$OPEN_EXP" ]; then
      fail "Uncrystallized docs/exp/ files detected (close brainstorm/draft into docs/specs/ + docs/archived/ or git rm before merge): ${OPEN_EXP}"
    else
      pass "Exploration crystallization gate (docs/exp/ clean for merge)"
    fi
  fi
fi

# 7. .scratch/ loose-file hygiene gate (filesystem check, even when git-ignored)
if [ -d ".scratch" ]; then
  LOOSE_ROOT_SCRATCH=$(find .scratch -maxdepth 1 -type f ! -name '.DS_Store' 2>/dev/null || true)
  LOOSE_TASK_SCRATCH=""
  for d in .scratch/*; do
    [ -d "$d" ] || continue
    case "$d" in
      .scratch/tmp|.scratch/worktrees) continue ;;
    esac
    found=$(find "$d" -maxdepth 1 -type f ! -name 'plan.md' ! -name '.DS_Store' 2>/dev/null || true)
    if [ -n "$found" ]; then
      LOOSE_TASK_SCRATCH="${LOOSE_TASK_SCRATCH} ${found}"
    fi
  done
  if [ -n "$LOOSE_ROOT_SCRATCH" ] || [ -n "$LOOSE_TASK_SCRATCH" ]; then
    fail "Loose .scratch/ files detected (place throwaways in tmp/): ${LOOSE_ROOT_SCRATCH}${LOOSE_TASK_SCRATCH}"
  else
    pass "Scratch hygiene gate (.scratch/ structure clean)"
  fi
fi

# 8. Tiered agent file size & language purity gate (when --check-sizes is set)
check_ceiling() {
  file="$1"
  limit="$2"
  [ -f "$file" ] || return 0
  chars=$(wc -m < "$file" | tr -d ' ')
  if [ "$chars" -gt "$limit" ]; then
    fail "Size budget exceeded: ${file} (${chars} > ${limit} chars)"
  else
    pass "Size budget ok: ${file} (${chars}/${limit} chars)"
  fi
}

if [ "$CHECK_SIZES" = "true" ]; then
  check_ceiling "AGENTS.md" 2500
  check_ceiling "templates/AGENTS.md" 2500
  check_ceiling ".agents/rules/jarn-core.md" 3000
  if [ -f "AGENTS.md" ] && [ -f ".agents/rules/jarn-core.md" ]; then
    a_chars=$(wc -m < "AGENTS.md" | tr -d ' ')
    c_chars=$(wc -m < ".agents/rules/jarn-core.md" | tr -d ' ')
    l0_total=$((a_chars + c_chars))
    if [ "$l0_total" -gt 5000 ]; then
      fail "Size budget exceeded: L0 combined AGENTS.md + jarn-core.md (${l0_total} > 5000 chars)"
    else
      pass "Size budget ok: L0 combined (${l0_total}/5000 chars)"
    fi
  fi
  for rf in .agents/rules/jarn-*.md; do
    [ -f "$rf" ] || continue
    [ "$rf" = ".agents/rules/jarn-core.md" ] && continue
    check_ceiling "$rf" 6000
  done
  for sf in .agents/skills/jarn-*/SKILL.md; do
    [ -f "$sf" ] || continue
    check_ceiling "$sf" 6000
    fm_name=$(awk 'NR==1 && $0!="---"{exit} NR>1 && $0=="---"{exit} /^name:/{sub(/^name:[[:space:]]*/, ""); gsub(/^["'\'']|["'\'']$/, ""); print; exit}' "$sf")
    fm_desc=$(awk 'NR==1 && $0!="---"{exit} NR>1 && $0=="---"{exit} /^description:/{sub(/^description:[[:space:]]*/, ""); gsub(/^["'\'']|["'\'']$/, ""); print; exit}' "$sf")
    if [ -n "$fm_name" ]; then
      n_len=$(printf '%s' "$fm_name" | wc -m | tr -d ' ')
      if [ "$n_len" -gt 64 ]; then
        fail "Frontmatter name exceeded: ${sf} (${n_len} > 64 chars)"
      else
        pass "Frontmatter name ok: ${sf} (${n_len}/64 chars)"
      fi
    fi
    if [ -n "$fm_desc" ]; then
      d_len=$(printf '%s' "$fm_desc" | wc -m | tr -d ' ')
      if [ "$d_len" -gt 1024 ]; then
        fail "Frontmatter description exceeded: ${sf} (${d_len} > 1024 chars)"
      else
        pass "Frontmatter description ok: ${sf} (${d_len}/1024 chars)"
      fi
    fi
  done
  for ref in .agents/skills/jarn-*/references/*.md; do
    [ -f "$ref" ] || continue
    check_ceiling "$ref" 8000
  done

  THAI_FOUND=false
  if command -v perl >/dev/null 2>&1; then
    if perl -CSD -ne 'if (/[\x{0E00}-\x{0E7F}]/) { exit 0 } END { exit 1 }' .agents/rules/jarn-*.md .agents/skills/jarn-*/SKILL.md .agents/skills/jarn-*/references/*.md 2>/dev/null; then
      THAI_FOUND=true
    fi
  elif LC_ALL=C grep -rn "$(printf '\340\270')" .agents/rules/ .agents/skills/ >/dev/null 2>&1; then
    THAI_FOUND=true
  fi
  if [ "$THAI_FOUND" = "true" ]; then
    fail "Non-English (Thai) text detected inside .agents/rules/ or .agents/skills/"
  else
    pass "Language purity gate (.agents/ English-only)"
  fi
fi

# 9. Custom verify command gate (if --cmd provided)
if [ -n "$VERIFY_CMD" ]; then
  echo "[RUN] ${VERIFY_CMD}"
  if sh -c "$VERIFY_CMD"; then
    pass "Verify command succeeded"
  else
    fail "Verify command failed: ${VERIFY_CMD}"
  fi
fi

if [ "$FAIL" -ne 0 ]; then
  echo "JARN VERIFY: FAIL" >&2
  exit 1
fi
echo "JARN VERIFY: PASS"
