#!/bin/sh
# Initialize, adopt, or globally sync the Jarn v2 Swarm-Native AI Blueprint.
# Pure POSIX sh with zero external runtime dependencies.
# Usage:
#   Local (Team / CI repo — default):
#     install.sh [--local] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]
#   Global (Native tool-home skill sync — zero cross-folder permission prompts):
#     install.sh --global [--targets gemini,claude,cursor] [--init <target-dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]

set -eu

REPO="${JARN_REPO:-noyzilla/jarn}"
VERSION="${JARN_VERSION:-latest}"
METHOD="${JARN_METHOD:-curl}"

INSTALL_SCOPE="local"
SAFETY_MODE="safe"
CREATE_SHIMS=false
TARGETS=""
INIT_DIR=""
TARGET_DIR="."
FROM_LOCAL=""

while [ $# -gt 0 ]; do
  case "$1" in
    --global) INSTALL_SCOPE="global"; shift 1 ;;
    --local) INSTALL_SCOPE="local"; shift 1 ;;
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
      echo "Usage: install.sh [--global|--local] [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]"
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
  VERSION="local"
  cp -R "${FROM_LOCAL}/.agents" "${TMP_DIR}/.agents"
  cp -R "${FROM_LOCAL}/templates" "${TMP_DIR}/templates"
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

# Helper: apply selected Safety Profile and resolved version to a newly created AGENTS.md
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

# Helper: sync skills into a specific native skills directory and bundle version/migration assets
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

  # Bundle VERSION + reference templates inside jarn-framework-update/assets/ for global & local migrations
  update_assets="${skills_dest}/jarn-framework-update/assets"
  if [ -d "${skills_dest}/jarn-framework-update" ]; then
    mkdir -p "${update_assets}/templates"
    ASSET_VER="${VERSION}"
    if [ "${ASSET_VER}" = "local" ] && [ -f "${TMP_DIR}/templates/AGENTS.md" ]; then
      ASSET_VER=$(sed -nE 's/.*Jarn\*\*: `([^`]+)`.*/\1/p' "${TMP_DIR}/templates/AGENTS.md" | head -n 1)
      ASSET_VER="${ASSET_VER:-local}"
    fi
    printf '%s\n' "${ASSET_VER}" > "${update_assets}/VERSION"
    [ -f "${TMP_DIR}/templates/AGENTS.md" ] && cp "${TMP_DIR}/templates/AGENTS.md" "${update_assets}/templates/AGENTS.md"
    [ -f "${TMP_DIR}/templates/ARCHITECTURE.md" ] && cp "${TMP_DIR}/templates/ARCHITECTURE.md" "${update_assets}/templates/ARCHITECTURE.md"
    [ -f "${TMP_DIR}/templates/docs/README.md" ] && cp "${TMP_DIR}/templates/docs/README.md" "${update_assets}/templates/docs-README.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/spec.md" ] && cp "${TMP_DIR}/.agents/templates/docs/spec.md" "${update_assets}/templates/spec.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/adr.md" ] && cp "${TMP_DIR}/.agents/templates/docs/adr.md" "${update_assets}/templates/adr.md"
    [ -f "${TMP_DIR}/.agents/templates/docs/exp.md" ] && cp "${TMP_DIR}/.agents/templates/docs/exp.md" "${update_assets}/templates/exp.md"
    [ -f "${TMP_DIR}/.agents/templates/scratch/plan.md" ] && cp "${TMP_DIR}/.agents/templates/scratch/plan.md" "${update_assets}/templates/plan.md"
    [ -f "${TMP_DIR}/.agents/templates/scratch/task-packet.md" ] && cp "${TMP_DIR}/.agents/templates/scratch/task-packet.md" "${update_assets}/templates/task-packet.md"
  fi
}

# ======================================================================
# GLOBAL MODE: Sync on-demand skills into native AI tool homes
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
  OLD_IFS="$IFS"
  IFS=','
  for tool in ${TARGETS}; do
    IFS="$OLD_IFS"
    case "${tool}" in
      gemini)
        sync_skills_to_dir "${HOME}/.gemini/skills"
        SYNCED_DIRS="${SYNCED_DIRS} ~/.gemini/skills"
        if [ -d "${HOME}/.gemini/antigravity" ]; then
          sync_skills_to_dir "${HOME}/.gemini/antigravity/skills"
          SYNCED_DIRS="${SYNCED_DIRS} ~/.gemini/antigravity/skills"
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

  echo "======================================================================"
  echo "  Jarn v2 Global Skill Sync Complete (${VERSION})"
  echo "======================================================================"
  echo "  Synced native skill homes:${SYNCED_DIRS}"
  echo "  Note: Global GEMINI.md / CLAUDE.md files were NOT modified."

  # Optional: seed thin self-contained AGENTS.md into a project without .agents/
  if [ -n "${INIT_DIR}" ]; then
    mkdir -p "${INIT_DIR}"
    INIT_ABS=$(cd "${INIT_DIR}" && pwd)
    if [ ! -f "${INIT_ABS}/AGENTS.md" ]; then
      cp "${TMP_DIR}/templates/AGENTS.md" "${INIT_ABS}/AGENTS.md"
      apply_mode_to_agents "${INIT_ABS}/AGENTS.md"
      echo "  Seeded thin AGENTS.md into: ${INIT_ABS}/AGENTS.md (mode=${SAFETY_MODE})"
    else
      echo "  Preserved existing AGENTS.md in: ${INIT_ABS}/AGENTS.md (not overwritten)"
    fi
    if [ "${CREATE_SHIMS}" = "true" ]; then
      seed_shims "${INIT_ABS}"
    fi
  fi
  echo "======================================================================"
  exit 0
fi

# ======================================================================
# LOCAL MODE: Sync .agents/ + Shadow Templates + Zero-Conflict Seeding
# ======================================================================
mkdir -p "${TARGET_DIR}"
TARGET_ABS_DIR=$(cd "${TARGET_DIR}" && pwd)

OLD_VERSION=""
if [ -f "${TARGET_ABS_DIR}/.agents/.jarn-version" ]; then
  OLD_VERSION=$(cat "${TARGET_ABS_DIR}/.agents/.jarn-version")
fi

# Clean up legacy v1 and current Jarn-owned files before syncing
rm -rf "${TARGET_ABS_DIR}/.agents/rules/jarn" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.agents/rules/jarn-"* 2>/dev/null || true
rm -rf "${TARGET_ABS_DIR}/.agents/skills/jarn-"* 2>/dev/null || true
rm -rf "${TARGET_ABS_DIR}/.agents/templates" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.agents/hooks.json" 2>/dev/null || true
rm -f "${TARGET_ABS_DIR}/.agents/scripts/hook-guard.sh" "${TARGET_ABS_DIR}/.agents/scripts/jarn-verify.sh" "${TARGET_ABS_DIR}/.agents/scripts/jarn-framework-update.sh" 2>/dev/null || true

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

PRESERVED_COUNT=$(wc -l < "${PRESERVED_RECORD}" | tr -d ' ')
if [ -z "${OLD_VERSION}" ]; then
  if [ "${PRESERVED_COUNT}" -eq 0 ]; then SCENARIO="greenfield"; else SCENARIO="brownfield"; fi
elif [ "${OLD_VERSION}" = "${VERSION}" ]; then
  SCENARIO="update-same"
else
  SCENARIO="update-upgrade"
fi

echo ""
echo "======================================================================"
echo "  Jarn v2 Local Sync (${SCENARIO} | ${VERSION} | mode=${SAFETY_MODE})"
echo "======================================================================"
if [ -s "${CREATED_RECORD}" ]; then
  echo "  Seeded:"
  while IFS= read -r item; do echo "    + ${item}"; done < "${CREATED_RECORD}"
fi
if [ -s "${PRESERVED_RECORD}" ]; then
  echo "  Preserved (not overwritten — compare with .agents/.jarn-templates/):"
  while IFS= read -r item; do echo "    = ${item}"; done < "${PRESERVED_RECORD}"
fi
if [ "${CREATE_SHIMS}" = "true" ]; then
  seed_shims "${TARGET_ABS_DIR}"
fi
echo "======================================================================"

echo "${VERSION}" > "${TARGET_ABS_DIR}/.agents/.jarn-version"
