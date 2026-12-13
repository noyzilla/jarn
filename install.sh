#!/bin/sh
# Initialize, adopt, update, or globally sync the Jarn v2 Swarm-Native AI Blueprint.
# Pure POSIX sh with zero external runtime dependencies.
# Usage:
#   Local Project Install (Default — vendors .agents/ into target project, like `npm install`):
#     curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh
#     sh install.sh [-l|--local] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]
#   Global Skill Sync (-g — syncs jarn-* skills into ~/.gemini, ~/.claude, ~/.cursor, like `npm install -g`):
#     sh install.sh -g [--rules] [--targets gemini,claude,cursor] [--init <target-dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]

set -eu

REPO="${JARN_REPO:-noyzilla/jarn}"
VERSION="${JARN_VERSION:-latest}"
METHOD="${JARN_METHOD:-curl}"

INSTALL_SCOPE="local"
SYNC_GLOBAL_RULES=false
SAFETY_MODE="safe"
CREATE_SHIMS=false
TARGETS=""
INIT_DIR=""
TARGET_DIR="."
FROM_LOCAL=""

while [ $# -gt 0 ]; do
  case "$1" in
    -g|--global) INSTALL_SCOPE="global"; shift 1 ;;
    -l|--local) INSTALL_SCOPE="local"; shift 1 ;;
    --rules) SYNC_GLOBAL_RULES=true; shift 1 ;;
    --shims) CREATE_SHIMS=true; shift 1 ;;
    --mode)
      SAFETY_MODE="${2:-safe}"
      if [ "$SAFETY_MODE" != "safe" ] && [ "$SAFETY_MODE" != "fast" ]; then
        echo "Error: --mode must be 'safe' or 'fast'." >&2
        exit 2
      fi
      shift 2
      ;;
    --targets) TARGETS="${2:-}"; shift 2 ;;
    --init) INIT_DIR="${2:-.}"; shift 2 ;;
    --from-local) FROM_LOCAL="${2:-}"; shift 2 ;;
    gh|--gh) METHOD="gh"; shift 1 ;;
    -h|--help)
      echo "Usage: install.sh [-l|--local|-g|--global] [--rules] [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]"
      exit 0
      ;;
    -*) echo "Error: Unknown option '$1'" >&2; exit 2 ;;
    *) TARGET_DIR="$1"; shift 1 ;;
  esac
done

TMP_DIR=$(mktemp -d)
RECORD_DIR=$(mktemp -d)
trap 'rm -rf "${TMP_DIR}" "${RECORD_DIR}"' EXIT INT TERM

# Resolve source package (either --from-local or GitHub release/tarball)
if [ -n "${FROM_LOCAL}" ]; then
  if [ ! -d "${FROM_LOCAL}/.agents" ] || [ ! -d "${FROM_LOCAL}/templates" ]; then
    echo "Error: --from-local '${FROM_LOCAL}' must contain .agents/ and templates/." >&2
    exit 1
  fi
  cp -R "${FROM_LOCAL}/.agents" "${TMP_DIR}/.agents"
  cp -R "${FROM_LOCAL}/templates" "${TMP_DIR}/templates"
  RESOLVED_VER=$(sed -nE 's/.*Jarn\*\*: `([^`]+)`.*/\1/p' "${TMP_DIR}/templates/AGENTS.md" | head -n 1)
  VERSION="${RESOLVED_VER:-local}"
else
  if [ "${METHOD}" = "curl" ]; then
    HTTP_STATUS=$(curl -o /dev/null -s -w "%{http_code}" "https://api.github.com/repos/${REPO}" || echo "000")
    if [ "${HTTP_STATUS}" != "200" ] && command -v gh >/dev/null 2>&1; then
      METHOD="gh"
    fi
  fi

  if [ "${VERSION}" = "latest" ]; then
    if [ "${METHOD}" = "gh" ]; then
      VERSION=$(gh api "repos/${REPO}/releases/latest" -q '.tag_name' 2>/dev/null || echo "")
    else
      VERSION=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | head -n 1 | sed -E 's/.*"([^"]+)".*/\1/' || true)
    fi
    if [ -z "${VERSION}" ] || [ "${VERSION}" = "null" ]; then
      echo "Error: Could not resolve latest tag for ${REPO}." >&2
      exit 1
    fi
    echo "Resolved latest tag: ${VERSION}"
  fi

  DOWNLOADED=false
  if [ "${METHOD}" = "gh" ]; then
    if ! command -v gh >/dev/null 2>&1; then
      echo "Error: GitHub CLI 'gh' is required for --gh mode." >&2
      exit 1
    fi
    if gh release download "${VERSION}" --repo "${REPO}" --pattern "jarn.tar.gz" --dir "${TMP_DIR}" 2>/dev/null && [ -s "${TMP_DIR}/jarn.tar.gz" ]; then
      tar -xzf "${TMP_DIR}/jarn.tar.gz" -C "${TMP_DIR}"
      rm -f "${TMP_DIR}/jarn.tar.gz"
      DOWNLOADED=true
    else
      gh api "repos/${REPO}/tarball/${VERSION}" | tar -xz -C "${TMP_DIR}" --strip-components 1 || true
      [ -d "${TMP_DIR}/.agents" ] && DOWNLOADED=true
    fi
  else
    ASSET_URL="https://github.com/${REPO}/releases/download/${VERSION}/jarn.tar.gz"
    if curl -fsSL "${ASSET_URL}" -o "${TMP_DIR}/jarn.tar.gz" 2>/dev/null && [ -s "${TMP_DIR}/jarn.tar.gz" ]; then
      tar -xzf "${TMP_DIR}/jarn.tar.gz" -C "${TMP_DIR}"
      rm -f "${TMP_DIR}/jarn.tar.gz"
      DOWNLOADED=true
    else
      TARBALL_URL="https://github.com/${REPO}/tarball/${VERSION}"
      curl -fsSL "${TARBALL_URL}" | tar -xz -C "${TMP_DIR}" --strip-components 1 || true
      [ -d "${TMP_DIR}/.agents" ] && DOWNLOADED=true
    fi
  fi

  if [ "${DOWNLOADED}" != "true" ] || [ ! -d "${TMP_DIR}/.agents" ]; then
    echo "Error: Failed to download Jarn blueprint from '${REPO}@${VERSION}'." >&2
    exit 1
  fi
fi

# Helper: extract stamped Jarn version from an existing AGENTS.md (empty if absent/v1.x)
read_agents_version() {
  target_agents="$1"
  [ -f "${target_agents}" ] || return 0
  sed -nE 's/.*Jarn\*\*: `([^`]+)`.*/\1/p' "${target_agents}" | head -n 1
}

# Helper: apply selected Safety Profile and resolved version to a newly seeded AGENTS.md
apply_mode_to_agents() {
  agents_file="$1"
  [ -f "${agents_file}" ] || return 0
  if [ "${SAFETY_MODE}" = "fast" ]; then
    sed 's/Safety Profile\*\*: `safe`/Safety Profile**: `fast`/' "${agents_file}" > "${agents_file}.tmp"
    mv "${agents_file}.tmp" "${agents_file}"
  fi
  case "${VERSION}" in
    v[0-9]*)
      sed 's/Jarn\*\*: `v[0-9][^`]*`/Jarn**: `'"${VERSION}"'`/' "${agents_file}" > "${agents_file}.tmp"
      mv "${agents_file}.tmp" "${agents_file}"
      ;;
  esac
}

# Helper: create opt-in tool pointer shims without overwriting existing files
seed_shims() {
  dest_root="$1"
  SHIM_CREATED=""
  SHIM_SKIPPED=""

  if [ ! -f "${dest_root}/CLAUDE.md" ]; then
    printf '# Claude Code Entrypoint\n\nRead and follow `AGENTS.md` at the repository root as the single source of truth.\n' > "${dest_root}/CLAUDE.md"
    SHIM_CREATED="${SHIM_CREATED} CLAUDE.md"
  else
    SHIM_SKIPPED="${SHIM_SKIPPED} CLAUDE.md"
  fi

  if [ ! -f "${dest_root}/GEMINI.md" ]; then
    printf '# Gemini Entrypoint\n\nRead and follow `AGENTS.md` at the repository root as the single source of truth.\n' > "${dest_root}/GEMINI.md"
    SHIM_CREATED="${SHIM_CREATED} GEMINI.md"
  else
    SHIM_SKIPPED="${SHIM_SKIPPED} GEMINI.md"
  fi

  if [ ! -f "${dest_root}/.cursor/rules/jarn.mdc" ]; then
    mkdir -p "${dest_root}/.cursor/rules"
    printf -- '---\ndescription: "Jarn v2 entrypoint pointer"\nalwaysApply: true\n---\n\nRead and follow `AGENTS.md` at the repository root as the single source of truth.\n' > "${dest_root}/.cursor/rules/jarn.mdc"
    SHIM_CREATED="${SHIM_CREATED} .cursor/rules/jarn.mdc"
  else
    SHIM_SKIPPED="${SHIM_SKIPPED} .cursor/rules/jarn.mdc"
  fi

  [ -n "${SHIM_CREATED}" ] && echo "  Shims created:  ${SHIM_CREATED}"
  [ -n "${SHIM_SKIPPED}" ] && echo "  Shims skipped (existing):${SHIM_SKIPPED}"
}

# Helper: sync skills into a skills directory and bundle version/migration assets
sync_skills_to_dir() {
  skills_dest="$1"
  mkdir -p "${skills_dest}"
  rm -rf "${skills_dest}/jarn-"* 2>/dev/null || true
  for skill_dir in "${TMP_DIR}/.agents/skills/jarn-"*; do
    if [ -d "${skill_dir}" ]; then
      skill_name="${skill_dir##*/}"
      mkdir -p "${skills_dest}/${skill_name}"
      cp -R "${skill_dir}/." "${skills_dest}/${skill_name}/"
    fi
  done

  # Bundle VERSION + reference templates inside jarn-framework-update/assets/
  update_assets="${skills_dest}/jarn-framework-update/assets"
  if [ -d "${skills_dest}/jarn-framework-update" ]; then
    mkdir -p "${update_assets}/templates"
    printf '%s\n' "${VERSION}" > "${update_assets}/VERSION"
    [ -f "${TMP_DIR}/templates/AGENTS.md" ] && cp "${TMP_DIR}/templates/AGENTS.md" "${update_assets}/templates/AGENTS.md"
    [ -f "${TMP_DIR}/templates/ARCHITECTURE.md" ] && cp "${TMP_DIR}/templates/ARCHITECTURE.md" "${update_assets}/templates/ARCHITECTURE.md"
    [ -f "${TMP_DIR}/templates/docs/README.md" ] && cp "${TMP_DIR}/templates/docs/README.md" "${update_assets}/templates/docs-README.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/spec.md" ] && cp "${TMP_DIR}/.agents/templates/docs/spec.md" "${update_assets}/templates/spec.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/adr.md" ] && cp "${TMP_DIR}/.agents/templates/docs/adr.md" "${update_assets}/templates/adr.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/exp.md" ] && cp "${TMP_DIR}/.agents/templates/docs/exp.md" "${update_assets}/templates/exp.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/architecture.md" ] && cp "${TMP_DIR}/.agents/templates/docs/architecture.md" "${update_assets}/templates/architecture.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/design.md" ] && cp "${TMP_DIR}/.agents/templates/docs/design.md" "${update_assets}/templates/design.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/howto.md" ] && cp "${TMP_DIR}/.agents/templates/docs/howto.md" "${update_assets}/templates/howto.md"
    [ -f "${TMP_DIR}/.agents/templates/scratch/plan.md" ] && cp "${TMP_DIR}/.agents/templates/scratch/plan.md" "${update_assets}/templates/plan.md"
    [ -f "${TMP_DIR}/.agents/templates/scratch/task-packet.md" ] && cp "${TMP_DIR}/.agents/templates/scratch/task-packet.md" "${update_assets}/templates/task-packet.md"
  fi
}

# ======================================================================
# GLOBAL MODE (-g / --global): Sync on-demand skills into native homes
# ======================================================================
if [ "${INSTALL_SCOPE}" = "global" ]; then
  if [ -z "${TARGETS}" ]; then
    DETECTED=""
    [ -d "${HOME}/.gemini" ] && DETECTED="${DETECTED},gemini"
    [ -d "${HOME}/.claude" ] && DETECTED="${DETECTED},claude"
    [ -d "${HOME}/.cursor" ] && DETECTED="${DETECTED},cursor"
    TARGETS="${DETECTED#,}"
    [ -z "${TARGETS}" ] && TARGETS="gemini"
  fi

  SYNCED_DIRS=""
  SYNCED_RULES=""
  OLD_IFS="$IFS"
  IFS=','
  for tool in ${TARGETS}; do
    IFS="$OLD_IFS"
    case "${tool}" in
      gemini)
        sync_skills_to_dir "${HOME}/.gemini/config/skills"
        SYNCED_DIRS="${SYNCED_DIRS} ~/.gemini/config/skills"
        sync_skills_to_dir "${HOME}/.gemini/skills"
        SYNCED_DIRS="${SYNCED_DIRS} ~/.gemini/skills"
        if [ -d "${HOME}/.gemini/antigravity" ]; then
          sync_skills_to_dir "${HOME}/.gemini/antigravity/skills"
          SYNCED_DIRS="${SYNCED_DIRS} ~/.gemini/antigravity/skills"
        fi
        if [ "${SYNC_GLOBAL_RULES}" = "true" ]; then
          mkdir -p "${HOME}/.gemini/config/rules"
          rm -f "${HOME}/.gemini/config/rules/jarn-"* 2>/dev/null || true
          for rule_file in "${TMP_DIR}/.agents/rules/jarn-"*; do
            [ -f "${rule_file}" ] && cp "${rule_file}" "${HOME}/.gemini/config/rules/"
          done
          SYNCED_RULES="${SYNCED_RULES} ~/.gemini/config/rules"
        fi
        ;;
      claude)
        sync_skills_to_dir "${HOME}/.claude/skills"
        SYNCED_DIRS="${SYNCED_DIRS} ~/.claude/skills"
        ;;
      cursor)
        sync_skills_to_dir "${HOME}/.cursor/skills"
        SYNCED_DIRS="${SYNCED_DIRS} ~/.cursor/skills"
        ;;
      *)
        echo "Warning: Unknown target '${tool}' skipped (supported: gemini, claude, cursor)." >&2
        ;;
    esac
  done
  IFS="$OLD_IFS"

  VERIFY_BIN_INSTALLED=""
  if [ -f "${TMP_DIR}/.agents/scripts/jarn-verify.sh" ]; then
    mkdir -p "${HOME}/.local/bin"
    cp "${TMP_DIR}/.agents/scripts/jarn-verify.sh" "${HOME}/.local/bin/jarn-verify"
    chmod +x "${HOME}/.local/bin/jarn-verify"
    VERIFY_BIN_INSTALLED="~/.local/bin/jarn-verify"
  fi

  echo "======================================================================"
  echo "  Jarn v2 Global Skill Sync Complete (-g | ${VERSION})"
  echo "======================================================================"
  echo "  Synced native skill homes:${SYNCED_DIRS}"
  [ -n "${SYNCED_RULES}" ] && echo "  Synced global rules:      ${SYNCED_RULES}"
  [ -n "${VERIFY_BIN_INSTALLED}" ] && echo "  Installed verifier CLI:   ${VERIFY_BIN_INSTALLED}"
  echo "  Note: Global GEMINI.md / CLAUDE.md files were NOT modified."

  if [ -n "${INIT_DIR}" ]; then
    mkdir -p "${INIT_DIR}"
    INIT_ABS=$(cd "${INIT_DIR}" && pwd)
    if [ ! -f "${INIT_ABS}/AGENTS.md" ]; then
      cp "${TMP_DIR}/templates/AGENTS.md" "${INIT_ABS}/AGENTS.md"
      apply_mode_to_agents "${INIT_ABS}/AGENTS.md"
      echo "  Seeded thin AGENTS.md into: ${INIT_ABS}/AGENTS.md (mode=${SAFETY_MODE})"
    else
      INIT_AGENTS_VER=$(read_agents_version "${INIT_ABS}/AGENTS.md")
      echo "  Preserved existing AGENTS.md in: ${INIT_ABS}/AGENTS.md (found=${INIT_AGENTS_VER:-v1.x/custom})"
      if [ "${INIT_AGENTS_VER}" != "${VERSION}" ]; then
        echo ""
        printf '%s\n' \
          "----------------------------------------------------------------------" \
          "  [AI NEXT STEP — GLOBAL PROJECT MIGRATION]" \
          "----------------------------------------------------------------------" \
          "  1. If on 'main' in safe mode, run 'git checkout -b chore/jarn-v2-upgrade'." \
          "  2. Invoke skill 'jarn-framework-update': read 'assets/MIGRATIONS.md'" \
          "     and diff 'assets/templates/AGENTS.md' against '${INIT_ABS}/AGENTS.md'." \
          "  3. Present a surgical Migration Plan via Adaptive Checkpoint" \
          "     ([,,p] Proceed | [,,a] Auto)." \
          "----------------------------------------------------------------------"
      fi
    fi
    if [ "${CREATE_SHIMS}" = "true" ]; then
      seed_shims "${INIT_ABS}"
    fi
  fi
  echo "======================================================================"
  exit 0
fi

# ======================================================================
# LOCAL MODE (Default): Sync .agents/ + Shadow Templates + Seeding
# ======================================================================
mkdir -p "${TARGET_DIR}"
TARGET_ABS_DIR=$(cd "${TARGET_DIR}" && pwd)

OLD_VERSION=""
if [ -f "${TARGET_ABS_DIR}/.agents/.jarn-version" ]; then
  OLD_VERSION=$(cat "${TARGET_ABS_DIR}/.agents/.jarn-version")
fi
PRIOR_AGENTS_VER=$(read_agents_version "${TARGET_ABS_DIR}/AGENTS.md")

# Clean up legacy v1 framework files (never delete user in-flight .scratch/<task>/issues/*.md)
rm -rf "${TARGET_ABS_DIR}/.agents/rules/jarn" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.agents/rules/jarn-"* 2>/dev/null || true
rm -rf "${TARGET_ABS_DIR}/.agents/skills/jarn-"* 2>/dev/null || true
rm -rf "${TARGET_ABS_DIR}/.agents/templates" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.agents/hooks.json" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.agents/scripts/hook-guard.sh" "${TARGET_ABS_DIR}/.agents/scripts/jarn-verify.sh" "${TARGET_ABS_DIR}/.agents/scripts/jarn-framework-update.sh" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/scratch/issues/0000-template.md" "${TARGET_ABS_DIR}/scratch/plan.md" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.scratch/issues/0000-template.md" "${TARGET_ABS_DIR}/.scratch/plan.md" 2>/dev/null || true
rmdir "${TARGET_ABS_DIR}/scratch/issues" "${TARGET_ABS_DIR}/scratch" "${TARGET_ABS_DIR}/.scratch/issues" 2>/dev/null || true

# Detect legacy v1 project artifacts requiring semantic migration
LEGACY_NOTES=""
if [ -f "${TARGET_ABS_DIR}/REVIEW.md" ] || [ -f "${TARGET_ABS_DIR}/DESIGN.md" ]; then
  LEGACY_NOTES="${LEGACY_NOTES} root-REVIEW/DESIGN"
fi
if [ -d "${TARGET_ABS_DIR}/.scratch" ]; then
  INFLIGHT_ISSUES=$(find "${TARGET_ABS_DIR}/.scratch" -mindepth 3 -maxdepth 3 -path '*/issues/*.md' 2>/dev/null | wc -l | tr -d ' ')
  if [ "${INFLIGHT_ISSUES}" -gt 0 ]; then
    LEGACY_NOTES="${LEGACY_NOTES} .scratch/*/issues(${INFLIGHT_ISSUES})"
  fi
fi

# Sync rules, skills, scripts, templates
mkdir -p "${TARGET_ABS_DIR}/.agents/rules" "${TARGET_ABS_DIR}/.agents/scripts"
for rule_file in "${TMP_DIR}/.agents/rules/jarn-"*; do
  [ -f "${rule_file}" ] && cp "${rule_file}" "${TARGET_ABS_DIR}/.agents/rules/"
done

sync_skills_to_dir "${TARGET_ABS_DIR}/.agents/skills"

if [ -f "${TMP_DIR}/.agents/scripts/jarn-verify.sh" ]; then
  cp "${TMP_DIR}/.agents/scripts/jarn-verify.sh" "${TARGET_ABS_DIR}/.agents/scripts/jarn-verify.sh"
  chmod +x "${TARGET_ABS_DIR}/.agents/scripts/jarn-verify.sh"
fi

if [ -d "${TMP_DIR}/.agents/templates" ]; then
  mkdir -p "${TARGET_ABS_DIR}/.agents/templates"
  cp -R "${TMP_DIR}/.agents/templates/." "${TARGET_ABS_DIR}/.agents/templates/"
fi

# Sync Shadow Templates
SHADOW_DIR="${TARGET_ABS_DIR}/.agents/.jarn-templates"
mkdir -p "${SHADOW_DIR}"
if [ -d "${TMP_DIR}/templates" ]; then
  rm -rf "${SHADOW_DIR:?}"/* "${SHADOW_DIR:?}"/.[!.]* 2>/dev/null || true
  cp -R "${TMP_DIR}/templates/." "${SHADOW_DIR}/"
fi

GITIGNORE_FILE="${TARGET_ABS_DIR}/.agents/.gitignore"
if [ ! -f "${GITIGNORE_FILE}" ] || ! grep -q "^.jarn-templates/" "${GITIGNORE_FILE}"; then
  echo ".jarn-templates/" >> "${GITIGNORE_FILE}"
fi

# Zero-Conflict Seeding
CREATED_RECORD="${RECORD_DIR}/created.list"
PRESERVED_RECORD="${RECORD_DIR}/preserved.list"
touch "${CREATED_RECORD}" "${PRESERVED_RECORD}"

if [ -d "${SHADOW_DIR}" ]; then
  (
    cd "${SHADOW_DIR}"
    find . -type f
  ) | while IFS= read -r file_path; do
    rel_path="${file_path#./}"
    dest_file="${TARGET_ABS_DIR}/${rel_path}"
    dest_dir=$(dirname "${dest_file}")
    if [ ! -f "${dest_file}" ]; then
      mkdir -p "${dest_dir}"
      cp "${SHADOW_DIR}/${rel_path}" "${dest_file}"
      [ "${rel_path}" = "AGENTS.md" ] && apply_mode_to_agents "${dest_file}"
      echo "${rel_path}" >> "${CREATED_RECORD}"
    else
      echo "${rel_path}" >> "${PRESERVED_RECORD}"
    fi
  done
fi

if command -v git >/dev/null 2>&1 && [ ! -d "${TARGET_ABS_DIR}/.git" ]; then
  (cd "${TARGET_ABS_DIR}" && git init -q)
fi

TARGET_BRANCH=""
if command -v git >/dev/null 2>&1 && git -C "${TARGET_ABS_DIR}" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  TARGET_BRANCH=$(git -C "${TARGET_ABS_DIR}" branch --show-current 2>/dev/null || echo "")
fi

CURRENT_AGENTS_VER=$(read_agents_version "${TARGET_ABS_DIR}/AGENTS.md")
PRESERVED_COUNT=$(wc -l < "${PRESERVED_RECORD}" | tr -d ' ')

if [ -z "${OLD_VERSION}" ]; then
  if [ "${PRESERVED_COUNT}" -eq 0 ]; then
    SCENARIO="greenfield"
  elif [ -n "${PRIOR_AGENTS_VER}" ] && [ "${PRIOR_AGENTS_VER}" != "${VERSION}" ]; then
    SCENARIO="update-upgrade"
  elif [ -n "${LEGACY_NOTES}" ]; then
    SCENARIO="update-upgrade"
  else
    SCENARIO="brownfield"
  fi
elif [ "${OLD_VERSION}" != "${VERSION}" ] || [ "${CURRENT_AGENTS_VER}" != "${VERSION}" ]; then
  SCENARIO="update-upgrade"
else
  SCENARIO="update-same"
fi

echo "${VERSION}" > "${TARGET_ABS_DIR}/.agents/.jarn-version"

echo ""
echo "======================================================================"
case "${SCENARIO}" in
  greenfield)
    echo "  Jarn v2 Initialized — Greenfield (${VERSION} | mode=${SAFETY_MODE})"
    echo "======================================================================"
    echo "  Seeded .agents/ (rules, skills, templates, jarn-verify.sh) and root docs."
    [ "${CREATE_SHIMS}" = "true" ] && seed_shims "${TARGET_ABS_DIR}"
    echo ""
    printf '%s\n' \
      "----------------------------------------------------------------------" \
      "  [AI NEXT STEP — GREENFIELD SETUP]" \
      "----------------------------------------------------------------------" \
      "  1. Inspect project manifests and fill <project_name> plus Setup, Build," \
      "     Tests, and Lint commands in 'AGENTS.md' (see" \
      "     'docs/howto/language-presets.md')." \
      "  2. Tailor 'README.md' and 'CONTEXT.md' without destructive edits." \
      "  3. Present a concise setup plan via Adaptive Checkpoint" \
      "     ([,,p] Proceed | [,,a] Auto)." \
      "----------------------------------------------------------------------"
    ;;
  brownfield)
    echo "  Jarn v2 Adopted — Brownfield (${VERSION} | mode=${SAFETY_MODE})"
    echo "======================================================================"
    echo "  Synchronized:     .agents/ (rules, skills, templates, jarn-verify.sh)"
    echo "  Shadow templates: .agents/.jarn-templates/"
    [ -n "${TARGET_BRANCH}" ] && echo "  Active branch:    ${TARGET_BRANCH}"
    if [ -s "${PRESERVED_RECORD}" ]; then
      echo "  Preserved existing files (not overwritten):"
      while IFS= read -r item; do echo "    = ${item}"; done < "${PRESERVED_RECORD}"
    fi
    if [ -s "${CREATED_RECORD}" ]; then
      echo "  Seeded missing blueprint files:"
      while IFS= read -r item; do echo "    + ${item}"; done < "${CREATED_RECORD}"
    fi
    [ "${CREATE_SHIMS}" = "true" ] && seed_shims "${TARGET_ABS_DIR}"
    echo ""
    printf '%s\n' \
      "----------------------------------------------------------------------" \
      "  [AI NEXT STEP — BROWNFIELD ADOPTION]" \
      "----------------------------------------------------------------------" \
      "  1. If on 'main' in safe mode, run 'git checkout -b chore/jarn-v2-adopt'" \
      "     first so synced '.agents/' files move onto an isolated branch." \
      "  2. Follow '.agents/skills/jarn-framework-update/SKILL.md': compare" \
      "     '.agents/.jarn-templates/' with preserved project docs, synthesize" \
      "     Subsystem Ownership Registry from existing modules/specs, and" \
      "     preserve all existing project commands." \
      "  3. Present a surgical Adoption Plan via Adaptive Checkpoint" \
      "     ([,,p] Proceed | [,,a] Auto), then run 'jarn-verify.sh --check-sizes'." \
      "----------------------------------------------------------------------"
    ;;
  update-upgrade)
    echo "  Jarn v2 Upgraded (${OLD_VERSION:-${PRIOR_AGENTS_VER:-v1.x}} -> ${VERSION} | mode=${SAFETY_MODE})"
    echo "======================================================================"
    echo "  Refreshed:        .agents/ (legacy v1 rules/hooks purged)"
    echo "  Shadow templates: .agents/.jarn-templates/"
    echo "  AGENTS.md stamp:  ${CURRENT_AGENTS_VER:-v1.x/unstamped} (target: ${VERSION})"
    [ -n "${TARGET_BRANCH}" ] && echo "  Active branch:    ${TARGET_BRANCH}"
    [ -n "${LEGACY_NOTES}" ] && echo "  Legacy detected: ${LEGACY_NOTES}"
    if [ -s "${CREATED_RECORD}" ]; then
      echo "  Seeded new blueprint files:"
      while IFS= read -r item; do echo "    + ${item}"; done < "${CREATED_RECORD}"
    fi
    [ "${CREATE_SHIMS}" = "true" ] && seed_shims "${TARGET_ABS_DIR}"
    echo ""
    printf '%s\n' \
      "----------------------------------------------------------------------" \
      "  [AI NEXT STEP — FRAMEWORK UPGRADE]" \
      "----------------------------------------------------------------------" \
      "  1. Branch Gate: if on 'main' in safe mode, immediately run" \
      "     'git checkout -b chore/jarn-v2-upgrade' to carry synced '.agents/'" \
      "     onto an isolated branch before editing docs." \
      "  2. Follow '.agents/skills/jarn-framework-update/SKILL.md' and" \
      "     '.agents/skills/jarn-framework-update/assets/MIGRATIONS.md'" \
      "     ('${CURRENT_AGENTS_VER:-v1.x}' -> '${VERSION}'): synthesize Subsystem" \
      "     Registry from 'docs/specs/*', preserve Active Commands, extract" \
      "     custom REVIEW.md/DESIGN.md rules before removing empty boilerplate," \
      "     fix dead v1 links in root docs/shims, and rename '.scratch/*/issues'" \
      "     to 'packets/' if present." \
      "  3. Present a surgical Migration Plan via Adaptive Checkpoint" \
      "     ([,,p] Proceed | [,,a] Auto), then run 'jarn-verify.sh --check-sizes'." \
      "----------------------------------------------------------------------"
    ;;
  update-same)
    echo "  Jarn v2 Re-synchronized (${VERSION} | mode=${SAFETY_MODE})"
    echo "======================================================================"
    echo "  .agents/ and AGENTS.md (${CURRENT_AGENTS_VER}) are up to date."
    if [ -s "${CREATED_RECORD}" ]; then
      echo "  Recovered missing blueprint files:"
      while IFS= read -r item; do echo "    + ${item}"; done < "${CREATED_RECORD}"
    fi
    [ "${CREATE_SHIMS}" = "true" ] && seed_shims "${TARGET_ABS_DIR}"
    echo "======================================================================"
    ;;
esac
