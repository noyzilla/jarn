#!/bin/sh
# Jarn v2 Tool-Agnostic Automated Verification Gate (POSIX sh).
# Usage:
#   sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]

set -eu

MODE=""
SCOPE=""
CHECK_SIZES=false
VERIFY_CMD=""
FAIL=0

while [ $# -gt 0 ]; do
  case "$1" in
    --mode) MODE="${2:-}"; shift 2 ;;
    --scope) SCOPE="${2:-}"; shift 2 ;;
    --check-sizes) CHECK_SIZES=true; shift 1 ;;
    --cmd) VERIFY_CMD="${2:-}"; shift 2 ;;
    -h|--help)
      echo "Usage: jarn-verify.sh [--mode safe|fast] [--scope 'pat1,pat2'] [--check-sizes] [--cmd '<cmd>']"
      exit 0
      ;;
    *) echo "Unknown option: $1" >&2; exit 2 ;;
  esac
done

# Auto-detect mode from AGENTS.md if not provided
if [ -z "$MODE" ] && [ -f "AGENTS.md" ]; then
  if grep -Eq '(Safety )?Profile\*\*: *`fast`' AGENTS.md 2>/dev/null; then
    MODE="fast"
  else
    MODE="safe"
  fi
fi
MODE="${MODE:-safe}"

pass() { echo "[PASS] $1"; }
fail() { echo "[FAIL] $1" >&2; FAIL=1; }

# 1. Branch isolation gate (safe mode only)
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  BRANCH=$(git branch --show-current 2>/dev/null || echo "")
  DIRTY=$(git status --porcelain 2>/dev/null || echo "")
  if [ "$MODE" = "safe" ] && [ "$BRANCH" = "main" ] && [ -n "$DIRTY" ]; then
    fail "Safe mode: uncommitted edits detected directly on 'main'. Use an isolated branch or worktree."
  else
    pass "Branch gate (mode=${MODE}, branch=${BRANCH:-detached})"
  fi

  # 2. Secret / .env leak gate
  ENV_LEAKS=$(printf '%s\n' "$DIRTY" | awk '{print $NF}' | grep -E '(^|/)\.env(\.[^.]+)?$' | grep -Ev '\.env\.(example|sample|template)$' || true)
  if [ -n "$ENV_LEAKS" ]; then
    fail "Secret exposure risk (.env tracked/modified): ${ENV_LEAKS}"
  else
    pass "Secret gate (no .env files touched)"
  fi

  # 3. Whitespace / conflict marker hygiene gate
  if git diff --check >/dev/null 2>&1 && git diff --cached --check >/dev/null 2>&1; then
    pass "Diff hygiene gate (git diff --check)"
  else
    fail "Diff hygiene failed (whitespace errors or conflict markers)"
  fi

  # 4. Write-scope enforcement gate (if --scope provided)
  if [ -n "$SCOPE" ] && [ -n "$DIRTY" ]; then
    OUT_OF_SCOPE=""
    CHANGED_FILES=$(printf '%s\n' "$DIRTY" | awk '{print $NF}')
    for f in $CHANGED_FILES; do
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
fi

# 5. Agent file size & language purity gate (when --check-sizes is set)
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
  check_ceiling ".agents/rules/jarn-core.md" 2500
  for rf in .agents/rules/jarn-*.md; do
    [ -f "$rf" ] || continue
    [ "$rf" = ".agents/rules/jarn-core.md" ] && continue
    check_ceiling "$rf" 3000
  done
  for sf in .agents/skills/jarn-*/SKILL.md; do
    [ -f "$sf" ] || continue
    check_ceiling "$sf" 3500
  done
  # Language purity in .agents/rules & .agents/skills (no Thai Unicode block U+0E00..U+0E7F)
  THAI_FOUND=false
  if command -v perl >/dev/null 2>&1; then
    if perl -CSD -ne 'if (/[\x{0E00}-\x{0E7F}]/) { exit 0 } END { exit 1 }' .agents/rules/jarn-*.md .agents/skills/jarn-*/SKILL.md 2>/dev/null; then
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

# 6. Custom verify command gate (if --cmd provided)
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
