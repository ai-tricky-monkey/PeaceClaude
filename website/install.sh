#!/usr/bin/env bash
# PeaceClaude One-Line Installer (macOS Universal & Linux amd64/arm64)
# Usage: curl -fsSL https://ai-tricky-monkey.github.io/PeaceClaude/install.sh | bash
set -euo pipefail

REPO="ai-tricky-monkey/PeaceClaude"
trim_ws() {
  local v="$1"
  v="${v#"${v%%[![:space:]]*}"}"
  v="${v%"${v##*[![:space:]]}"}"
  printf '%s' "$v"
}

FALLBACK_VER="v0.4.2"
RAW_VER=""
DRY_RUN=0
if [[ -n "${PEACECLAUDE_VERSION+x}" ]]; then
  RAW_VER="$(trim_ws "$PEACECLAUDE_VERSION")"
  if [[ -z "$RAW_VER" ]]; then
    echo "Error: PEACECLAUDE_VERSION cannot be blank or whitespace-only" >&2
    exit 1
  fi
elif [[ -n "${PEACEGATE_VERSION+x}" ]]; then
  RAW_VER="$(trim_ws "$PEACEGATE_VERSION")"
  if [[ -z "$RAW_VER" ]]; then
    echo "Error: PEACEGATE_VERSION cannot be blank or whitespace-only" >&2
    exit 1
  fi
fi
ALLOW_CHARS='^[0-9A-Za-z._-]+$'
VER_REGEX='^v?[0-9]+(\.[0-9]+){1,3}([._-][0-9A-Za-z._-]+)?$'
validate_version_str() {
  local v="$1"
  if [[ "$v" =~ [[:space:]] ]]; then
    echo "Error: invalid version '${v}' (contains whitespace)" >&2
    exit 1
  fi
  if [[ "$v" == -* || "$v" == *..* || ! "$v" =~ $ALLOW_CHARS || ! "$v" =~ $VER_REGEX ]]; then
    echo "Error: invalid version '${v}' (allowed: [0-9A-Za-z._-]+, no leading '-', no '..', expected semantic version such as 0.4.2 or v0.4.2)" >&2
    exit 1
  fi
}
if [[ -n "$RAW_VER" ]]; then
  RAW_VER_LOWER="$(printf '%s' "$RAW_VER" | tr '[:upper:]' '[:lower:]')"
  if [[ "$RAW_VER_LOWER" == "latest" ]]; then
    RAW_VER=""
  else
    validate_version_str "$RAW_VER"
  fi
fi
TAG=""
INSTALL_DIR="${PEACECLAUDE_INSTALL_DIR:-${PEACEGATE_INSTALL_DIR:-$HOME/.local/bin}}"
NO_APP=0
FORCE_APP=0
NO_LAUNCHD=0
UNINSTALL=0

usage() {
  cat <<'USAGE'
PeaceClaude One-Line Installer / Uninstaller

Usage:
  install.sh [options]

Options:
  -d, --dir <path>   CLI install directory (default: ~/.local/bin)
      --no-launchd   Skip registering LaunchAgent autostart (macOS)
      --no-app       Skip installing/removing /Applications/PeaceClaude.app (macOS)
      --app          Force installing PeaceClaude.app even with custom PEACECLAUDE_HOME
      --dry-run      Resolve latest release version and print download URL without installing
      --uninstall    Uninstall PeaceClaude and remove peaceclaude/pclaude/peacegate/pgate
  -h, --help         Show this help
USAGE
}

while [[ "$#" -gt 0 ]]; do
  case "$1" in
    -d|--dir)
      if [[ "$#" -lt 2 || -z "${2//[[:space:]]/}" ]]; then
        echo "Error: $1 requires a non-empty directory argument" >&2
        exit 1
      fi
      INSTALL_DIR="$2"
      shift 2
      ;;
    --no-launchd)
      NO_LAUNCHD=1
      shift
      ;;
    --no-app)
      NO_APP=1
      shift
      ;;
    --app)
      FORCE_APP=1
      NO_APP=0
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --uninstall)
      UNINSTALL=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

custom_home_env=0
default_home="${HOME%/}/.peaceclaude"
for env_val in "${PEACEGATE_HOME:-}" "${PEACECLAUDE_HOME:-}"; do
  norm_val="${env_val%/}"
  if [[ -n "$norm_val" && "$norm_val" != "$default_home" ]]; then
    custom_home_env=1
    break
  fi
done
if [[ "$NO_APP" != "1" && "$FORCE_APP" != "1" && "$custom_home_env" == "1" ]]; then
  NO_APP=1
  echo "==> Custom PEACEGATE_HOME detected; automatically enabling --no-app"
fi

if [[ -z "${INSTALL_DIR//[[:space:]]/}" ]]; then
  echo "Error: install directory cannot be empty" >&2
  exit 1
fi

while [[ "${#INSTALL_DIR}" -gt 1 && "$INSTALL_DIR" == */ ]]; do
  INSTALL_DIR="${INSTALL_DIR%/}"
done

if [[ "$UNINSTALL" == "1" ]]; then
  UNINSTALL_BIN=""
  for cand in "${INSTALL_DIR}/peaceclaude" "${INSTALL_DIR}/peacegate"; do
    if [[ -x "$cand" ]]; then
      UNINSTALL_BIN="$cand"
      break
    fi
  done
  if [[ -n "$UNINSTALL_BIN" ]]; then
    if [[ "$NO_APP" == "1" ]]; then
      if "$UNINSTALL_BIN" uninstall --help 2>&1 | grep -q -- '--no-app'; then
        "$UNINSTALL_BIN" uninstall --no-app || echo "Warning: ${UNINSTALL_BIN} uninstall --no-app exited non-zero; continuing binary/symlink cleanup." >&2
      else
        "$UNINSTALL_BIN" service stop >/dev/null 2>&1 || true
        echo "==> Skipped removing PeaceClaude.app (--no-app)"
      fi
    else
      "$UNINSTALL_BIN" uninstall || echo "Warning: ${UNINSTALL_BIN} uninstall exited non-zero; continuing binary/symlink cleanup." >&2
    fi
  fi
  REMOVED=0
  for alias_name in peaceclaude pclaude peacegate pgate; do
    target="${INSTALL_DIR}/${alias_name}"
    if [[ -e "$target" || -L "$target" ]]; then
      rm -f "$target"
      REMOVED=1
    fi
  done
  if [[ -n "$UNINSTALL_BIN" || "$REMOVED" == "1" ]]; then
    echo "==> Removed peaceclaude / pclaude / peacegate / pgate from ${INSTALL_DIR}"
  else
    echo "==> No PeaceClaude installation found in ${INSTALL_DIR} (checked peaceclaude, pclaude, peacegate, pgate)"
  fi
  exit 0
fi

OS="$(uname -s)"
MACHINE="$(uname -m)"

extract_tag_from_url() {
  local u="$1"
  printf '%s' "$u" | sed -nE 's|.*/releases/tag/([^/?#]+).*|\1|p' | head -n 1
}

resolve_latest_version() {
  local latest_page_url="${PEACECLAUDE_LATEST_URL:-https://github.com/${REPO}/releases/latest}"
  local latest_api_url="${PEACECLAUDE_LATEST_API_URL:-https://api.github.com/repos/${REPO}/releases/latest}"
  local loc="" eff="" tag=""

  # 1) Prefer GitHub releases/latest redirect (zero API rate limit).
  loc="$(curl -fsSI --connect-timeout 8 --max-time 15 "$latest_page_url" 2>/dev/null \
    | awk 'tolower($1)=="location:"{gsub(/\r/,"",$2); print $2; exit}' || true)"
  if [[ -n "$loc" ]]; then
    tag="$(extract_tag_from_url "$loc")"
  fi
  if [[ -z "$tag" ]]; then
    eff="$(curl -fsSI -L -o /dev/null -w '%{url_effective}' --connect-timeout 8 --max-time 15 "$latest_page_url" 2>/dev/null || true)"
    if [[ -n "$eff" ]]; then
      tag="$(extract_tag_from_url "$eff")"
    fi
  fi

  # 2) Fallback to GitHub Releases REST API.
  if [[ -z "$tag" ]]; then
    tag="$(curl -fsSL --connect-timeout 8 --max-time 15 -H "Accept: application/vnd.github+json" "$latest_api_url" 2>/dev/null \
      | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1 || true)"
  fi

  # 3) Custom release base URL mirror fallback only.
  if [[ -z "$tag" ]]; then
    if [[ -n "${PEACECLAUDE_RELEASE_BASE_URL:-${PEACEGATE_RELEASE_BASE_URL:-}}" ]]; then
      echo "Warning: failed to resolve latest release from GitHub; falling back to ${FALLBACK_VER} for custom release mirror" >&2
      tag="$FALLBACK_VER"
    else
      echo "Error: failed to resolve latest PeaceClaude release from GitHub. Check your network or set PEACECLAUDE_VERSION=${FALLBACK_VER} explicitly." >&2
      exit 1
    fi
  fi

  tag="$(trim_ws "$tag")"
  validate_version_str "$tag"
  printf '%s' "v${tag#v}"
}

if [[ -n "$RAW_VER" ]]; then
  TAG="v${RAW_VER#v}"
else
  TAG="$(resolve_latest_version)"
fi

RELEASE_BASE_URL="${PEACECLAUDE_RELEASE_BASE_URL:-${PEACEGATE_RELEASE_BASE_URL:-https://github.com/${REPO}/releases/download/${TAG}}}"

if [[ "$DRY_RUN" == "1" ]]; then
  case "$OS" in
    Darwin)
      ARCHIVE="peaceclaude-${TAG}-macos-universal.tar.gz"
      ;;
    Linux)
      case "$MACHINE" in
        x86_64|amd64) ARCH="amd64" ;;
        aarch64|arm64) ARCH="arm64" ;;
        *)
          echo "Unsupported Linux architecture: ${MACHINE} (supported: x86_64/amd64, arm64/aarch64)" >&2
          exit 1
          ;;
      esac
      ARCHIVE="PeaceClaude-${TAG}-linux-${ARCH}.tar.gz"
      ;;
    *)
      echo "Unsupported OS: ${OS}. For Windows, download the .zip archive from https://github.com/${REPO}/releases/tag/${TAG}" >&2
      exit 1
      ;;
  esac
  URL="${RELEASE_BASE_URL}/${ARCHIVE}"
  echo "TAG=${TAG}"
  echo "ARCHIVE=${ARCHIVE}"
  echo "URL=${URL}"
  echo "INSTALL_DIR=${INSTALL_DIR}"
  exit 0
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/peaceclaude-webinstall.XXXXXX")"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

atomic_install_bin() {
  local src="$1"
  mkdir -p "$INSTALL_DIR"
  local tmp_dst="${INSTALL_DIR}/peaceclaude.new.$$"
  cp "$src" "$tmp_dst"
  chmod 755 "$tmp_dst"
  mv -f "$tmp_dst" "${INSTALL_DIR}/peaceclaude"
  for alias_name in pclaude peacegate pgate; do
    rm -f "${INSTALL_DIR}/${alias_name}"
    ln -sf peaceclaude "${INSTALL_DIR}/${alias_name}"
  done
}

verify_archive_sha256() {
  local base_url="$1"
  local archive="$2"
  local sums_url="${base_url}/SHA256SUMS.txt"
  local sums_file="${TMP_DIR}/SHA256SUMS.txt"
  if curl -fsSL "$sums_url" -o "$sums_file" 2>/dev/null && [[ -s "$sums_file" ]]; then
    local target_line
    target_line="$(awk -v f="$archive" 'NF >= 2 { name=$NF; sub(/^\.\//, "", name); if (name == f) { print $1 "  " f; exit } }' "$sums_file")"
    if [[ -z "$target_line" ]]; then
      echo "Error: ${sums_url} does not contain a checksum entry for ${archive}" >&2
      exit 1
    fi
    printf '%s\n' "$target_line" > "${TMP_DIR}/TARGET.sha256"
    echo "==> Verifying SHA256 checksum for ${archive}..."
    if command -v sha256sum >/dev/null 2>&1; then
      (cd "$TMP_DIR" && sha256sum -c TARGET.sha256)
    elif command -v shasum >/dev/null 2>&1; then
      (cd "$TMP_DIR" && shasum -a 256 -c TARGET.sha256)
    else
      echo "Error: sha256sum or shasum is required to verify ${archive}" >&2
      exit 1
    fi
  else
    if [[ "${PEACEGATE_REQUIRE_SHA256:-0}" == "1" ]]; then
      echo "Error: failed to fetch ${sums_url} while PEACEGATE_REQUIRE_SHA256=1" >&2
      exit 1
    fi
    echo "Warning: SHA256SUMS.txt not found at ${sums_url}; continuing without checksum verification" >&2
  fi
}

echo "==> Installing PeaceClaude ${TAG} (${OS}/${MACHINE})..."

case "$OS" in
  Darwin)
    ARCHIVE="peaceclaude-${TAG}-macos-universal.tar.gz"
    URL="${RELEASE_BASE_URL}/${ARCHIVE}"
    echo "==> Downloading ${URL}"
    curl -fSL --progress-bar "$URL" -o "${TMP_DIR}/${ARCHIVE}"
    verify_archive_sha256 "$RELEASE_BASE_URL" "$ARCHIVE"
    tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "$TMP_DIR"

    INSTALLER=""
    if [[ -f "${TMP_DIR}/peaceclaude-${TAG}-macos-universal/install.sh" ]]; then
      INSTALLER="${TMP_DIR}/peaceclaude-${TAG}-macos-universal/install.sh"
    else
      INSTALLER="$(find "$TMP_DIR" -maxdepth 2 -type f -name 'install.sh' | head -n 1 || true)"
    fi

    if [[ -n "$INSTALLER" ]]; then
      chmod +x "$INSTALLER"
      INSTALLER_ARGS=(--dir "$INSTALL_DIR")
      if [[ "$NO_LAUNCHD" == "1" ]]; then
        INSTALLER_ARGS+=(--no-launchd)
      fi
      if [[ "$NO_APP" == "1" ]]; then
        INSTALLER_ARGS+=(--no-app)
      elif [[ "$FORCE_APP" == "1" ]]; then
        INSTALLER_ARGS+=(--app)
      fi
      PEACEGATE_INSTALL_DIR="$INSTALL_DIR" PEACECLAUDE_INSTALL_DIR="$INSTALL_DIR" bash "$INSTALLER" "${INSTALLER_ARGS[@]}"
    else
      BIN_SRC="$(find "$TMP_DIR" -maxdepth 3 -type f -name 'peaceclaude' | head -n 1 || true)"
      if [[ -z "$BIN_SRC" ]]; then
        BIN_SRC="$(find "$TMP_DIR" -maxdepth 3 -type f -name 'peacegate' | head -n 1 || true)"
      fi
      if [[ -z "$BIN_SRC" ]]; then
        echo "Error: failed to locate install.sh or peaceclaude binary inside ${ARCHIVE}" >&2
        exit 1
      fi
      atomic_install_bin "$BIN_SRC"
    fi
    ;;

  Linux)
    case "$MACHINE" in
      x86_64|amd64) ARCH="amd64" ;;
      aarch64|arm64) ARCH="arm64" ;;
      *)
        echo "Unsupported Linux architecture: ${MACHINE} (supported: x86_64/amd64, arm64/aarch64)" >&2
        exit 1
        ;;
    esac

    ARCHIVE="PeaceClaude-${TAG}-linux-${ARCH}.tar.gz"
    URL="${RELEASE_BASE_URL}/${ARCHIVE}"
    echo "==> Downloading ${URL}"
    curl -fSL --progress-bar "$URL" -o "${TMP_DIR}/${ARCHIVE}"
    verify_archive_sha256 "$RELEASE_BASE_URL" "$ARCHIVE"
    tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "$TMP_DIR"

    BIN_SRC=""
    if [[ -f "${TMP_DIR}/peaceclaude-${TAG}-linux-${ARCH}/peaceclaude" ]]; then
      BIN_SRC="${TMP_DIR}/peaceclaude-${TAG}-linux-${ARCH}/peaceclaude"
    else
      BIN_SRC="$(find "$TMP_DIR" -maxdepth 3 -type f -name 'peaceclaude' | head -n 1 || true)"
      if [[ -z "$BIN_SRC" ]]; then
        BIN_SRC="$(find "$TMP_DIR" -maxdepth 3 -type f -name 'peacegate' | head -n 1 || true)"
      fi
    fi

    if [[ -z "$BIN_SRC" ]]; then
      echo "Error: failed to locate peaceclaude binary inside ${ARCHIVE}" >&2
      exit 1
    fi

    atomic_install_bin "$BIN_SRC"
    echo "==> Installed to ${INSTALL_DIR}/peaceclaude (aliases: pclaude / peacegate / pgate)"
    echo "    Next: ${INSTALL_DIR}/peaceclaude service install"
    ;;

  *)
    echo "Unsupported OS: ${OS}. For Windows, download the .zip archive from https://github.com/${REPO}/releases/tag/${TAG}" >&2
    exit 1
    ;;
esac

if [[ -x "${INSTALL_DIR}/peaceclaude" ]]; then
  if [[ "${PEACECLAUDE_SKIP_EXEC_CHECK:-${PEACEGATE_SKIP_EXEC_CHECK:-0}}" == "1" ]]; then
    echo "==> Skipped CLI execution check (PEACECLAUDE_SKIP_EXEC_CHECK=1)"
  else
    echo -n "==> Verified CLI: "
    "${INSTALL_DIR}/peaceclaude" --version
  fi
fi

if [[ ":${PATH}:" != *":${INSTALL_DIR}:"* ]]; then
  echo ""
  echo "Note: Add ${INSTALL_DIR} to your PATH if 'peaceclaude' is not found:"
  echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
fi
