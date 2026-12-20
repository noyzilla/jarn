#!/bin/sh
# Bootstrap downloader for the Jarn v2 single-binary Go CLI (`jarn`).
# Pure POSIX sh — detects OS/arch, verifies SHA-256, installs `jarn`, and runs `jarn sync` (plus optional `init`/`clean`).
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh
#   sh install.sh [--targets gemini,claude,cursor] [--no-rules] [--init <dir>] [--mode safe|fast] [--clean [dir]] [--gh] [--from-local <dir>]

set -eu

REPO="${JARN_REPO:-noyzilla/jarn}"
VERSION="${JARN_VERSION:-latest}"
METHOD="${JARN_METHOD:-curl}"
INSTALL_DIR="${JARN_INSTALL_DIR:-${HOME}/.local/bin}"

TARGETS=""
NO_RULES=false
INIT_DIR=""
SAFETY_MODE="safe"
CLEAN_LOCAL=false
TARGET_DIR="."
FROM_LOCAL=""

while [ $# -gt 0 ]; do
  case "$1" in
    -g|--global|--rules) shift 1 ;;
    --no-rules) NO_RULES=true; shift 1 ;;
    --targets) TARGETS="${2:-}"; shift 2 ;;
    --init) INIT_DIR="${2:-.}"; shift 2 ;;
    --mode)
      SAFETY_MODE="${2:-safe}"
      if [ "$SAFETY_MODE" != "safe" ] && [ "$SAFETY_MODE" != "fast" ]; then
        echo "Error: --mode must be 'safe' or 'fast'." >&2
        exit 2
      fi
      shift 2
      ;;
    --clean|--clean-local) CLEAN_LOCAL=true; shift 1 ;;
    --from-local) FROM_LOCAL="${2:-}"; shift 2 ;;
    gh|--gh) METHOD="gh"; shift 1 ;;
    -h|--help)
      echo "Usage: install.sh [--targets gemini,claude,cursor] [--no-rules] [--init <dir>] [--mode safe|fast] [--clean [dir]] [--gh] [--from-local <dir>] [dir]"
      exit 0
      ;;
    -*) echo "Error: Unknown option '$1'" >&2; exit 2 ;;
    *) TARGET_DIR="$1"; shift 1 ;;
  esac
done

TMP_DIR=$(mktemp -d)
trap 'rm -rf "${TMP_DIR}"' EXIT INT TERM

mkdir -p "${INSTALL_DIR}"
BIN_PATH="${INSTALL_DIR}/jarn"

detect_platform() {
  raw_os=$(uname -s | tr '[:upper:]' '[:lower:]')
  case "${raw_os}" in
    darwin) OS="darwin" ;;
    linux) OS="linux" ;;
    *) echo "Error: Unsupported OS '${raw_os}' (supported: darwin, linux)." >&2; exit 1 ;;
  esac

  raw_arch=$(uname -m)
  case "${raw_arch}" in
    arm64|aarch64) ARCH="arm64" ;;
    x86_64|amd64) ARCH="amd64" ;;
    *) echo "Error: Unsupported architecture '${raw_arch}' (supported: arm64, amd64)." >&2; exit 1 ;;
  esac
}

verify_checksum() {
  file_path="$1"
  asset_name="$2"
  checksum_file="$3"
  [ -s "${checksum_file}" ] || return 0
  expected=$(awk -v name="${asset_name}" '$2 == name || $2 == "./" name { print $1; exit }' "${checksum_file}")
  if [ -z "${expected}" ]; then
    echo "Error: checksums.txt missing entry for ${asset_name}." >&2
    exit 1
  fi
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "${file_path}" | awk '{ print $1 }')
  elif command -v shasum >/dev/null 2>&1; then
    actual=$(shasum -a 256 "${file_path}" | awk '{ print $1 }')
  else
    echo "Warning: sha256sum/shasum not found; skipping checksum verification." >&2
    return 0
  fi
  if [ "${actual}" != "${expected}" ]; then
    echo "Error: SHA-256 mismatch for ${asset_name} (expected ${expected}, got ${actual})." >&2
    exit 1
  fi
}

if [ -n "${FROM_LOCAL}" ]; then
  if ! command -v go >/dev/null 2>&1; then
    echo "Error: Go is required to build jarn when using --from-local." >&2
    exit 1
  fi
  (cd "${FROM_LOCAL}" && CGO_ENABLED=0 go build -trimpath -o "${BIN_PATH}" ./cmd/jarn)
  chmod 755 "${BIN_PATH}"
else
  detect_platform
  ASSET_NAME="jarn-${OS}-${ARCH}"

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
      echo "Error: Could not resolve latest release tag for ${REPO}." >&2
      exit 1
    fi
  fi

  if [ "${METHOD}" = "gh" ]; then
    gh release download "${VERSION}" --repo "${REPO}" --pattern "${ASSET_NAME}" --dir "${TMP_DIR}"
    gh release download "${VERSION}" --repo "${REPO}" --pattern "checksums.txt" --dir "${TMP_DIR}" || true
  else
    BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
    curl -fsSL "${BASE_URL}/${ASSET_NAME}" -o "${TMP_DIR}/${ASSET_NAME}"
    curl -fsSL "${BASE_URL}/checksums.txt" -o "${TMP_DIR}/checksums.txt" 2>/dev/null || true
  fi

  verify_checksum "${TMP_DIR}/${ASSET_NAME}" "${ASSET_NAME}" "${TMP_DIR}/checksums.txt"
  mv "${TMP_DIR}/${ASSET_NAME}" "${BIN_PATH}"
  chmod 755 "${BIN_PATH}"
fi

echo "Installed jarn CLI: ${BIN_PATH} ($("${BIN_PATH}" version))"

SYNC_ARGS=""
[ -n "${TARGETS}" ] && SYNC_ARGS="${SYNC_ARGS} --targets ${TARGETS}"
[ "${NO_RULES}" = "true" ] && SYNC_ARGS="${SYNC_ARGS} --no-rules"
# shellcheck disable=SC2086
"${BIN_PATH}" sync ${SYNC_ARGS}

if [ -n "${INIT_DIR}" ]; then
  "${BIN_PATH}" init "${INIT_DIR}" --mode "${SAFETY_MODE}"
fi

if [ "${CLEAN_LOCAL}" = "true" ]; then
  "${BIN_PATH}" clean "${TARGET_DIR}"
fi
