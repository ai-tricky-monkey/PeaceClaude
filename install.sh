#!/usr/bin/env bash
# PeaceClaude local installer.
# Builds from source into ~/.local/bin/peaceclaude (+ pclaude / peacegate / pgate aliases) and runs `peaceclaude setup`.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_DIR="${PEACECLAUDE_INSTALL_DIR:-${PEACEGATE_INSTALL_DIR:-$HOME/.local/bin}}"
NO_LAUNCHD=0
NO_APP=0
FORCE_APP=0
UNINSTALL=0

usage() {
  cat <<'EOF'
PeaceClaude 安装脚本 (macOS)

用法:
  ./install.sh [选项]

选项:
  -d, --dir <path>   安装目录（默认 ~/.local/bin）
      --no-launchd   不注册 LaunchAgent 登录自启
      --no-app       跳过安装/移除 /Applications/PeaceClaude.app
      --app          即使设置自定义 PEACECLAUDE_HOME 也强制安装 PeaceClaude.app
      --uninstall    卸载 PeaceClaude 服务与启动器（保留档案数据）
  -h, --help         显示帮助
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    -d|--dir)
      if [ "$#" -lt 2 ] || [ -z "$(printf '%s' "${2:-}" | tr -d '[:space:]')" ]; then
        echo "✖ $1 需要指定非空路径参数" >&2
        exit 1
      fi
      INSTALL_DIR="$2"
      shift 2
      ;;
    --no-launchd) NO_LAUNCHD=1; shift ;;
    --no-app) NO_APP=1; shift ;;
    --app) FORCE_APP=1; NO_APP=0; shift ;;
    --uninstall) UNINSTALL=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

custom_home_env=0
default_home="${HOME%/}/.peaceclaude"
for env_val in "${PEACEGATE_HOME:-}" "${PEACECLAUDE_HOME:-}"; do
  norm_val="${env_val%/}"
  if [ -n "$norm_val" ] && [ "$norm_val" != "$default_home" ]; then
    custom_home_env=1
    break
  fi
done
if [ "$NO_APP" != "1" ] && [ "$FORCE_APP" != "1" ] && [ "$custom_home_env" = "1" ]; then
  NO_APP=1
  echo "ℹ 检测到自定义数据目录环境变量，自动启用 --no-app 以保护 /Applications/PeaceClaude.app"
fi

while [ "${#INSTALL_DIR}" -gt 1 ] && [ "${INSTALL_DIR%/}" != "$INSTALL_DIR" ]; do
  INSTALL_DIR="${INSTALL_DIR%/}"
done

if [ "$UNINSTALL" = "1" ]; then
  UNINSTALL_BIN=""
  for cand in "$INSTALL_DIR/peaceclaude" "$INSTALL_DIR/peacegate"; do
    [ -x "$cand" ] && { UNINSTALL_BIN="$cand"; break; }
  done
  if [ -n "$UNINSTALL_BIN" ]; then
    if [ "$NO_APP" = "1" ]; then
      if "$UNINSTALL_BIN" uninstall --help 2>&1 | grep -q -- '--no-app'; then
        "$UNINSTALL_BIN" uninstall --no-app || echo "⚠ 旧二进制 uninstall 执行失败，继续清理启动器与软链..." >&2
      else
        "$UNINSTALL_BIN" service stop >/dev/null 2>&1 || true
        echo "ℹ 已启用 --no-app：跳过移除 /Applications/PeaceClaude.app"
      fi
    else
      "$UNINSTALL_BIN" uninstall || echo "⚠ 旧二进制 uninstall 执行失败，继续清理启动器与软链..." >&2
    fi
  fi
  REMOVED=0
  for alias_name in peaceclaude pclaude peacegate pgate; do
    target="$INSTALL_DIR/$alias_name"
    if [ -e "$target" ] || [ -L "$target" ]; then
      rm -f "$target"
      REMOVED=1
    fi
  done
  if [ -n "$UNINSTALL_BIN" ] || [ "$REMOVED" = "1" ]; then
    echo "✔ 已移除 $INSTALL_DIR 下的 peaceclaude / pclaude / peacegate / pgate"
  else
    echo "未检测到 $INSTALL_DIR 下的 peaceclaude / pclaude / peacegate / pgate"
  fi
  exit 0
fi

command -v go >/dev/null 2>&1 || { echo "✖ 缺少 go 工具链，请先安装 Go 1.25+" >&2; exit 1; }
mkdir -p "$INSTALL_DIR"

VER="$(tr -d '[:space:]' < "$SCRIPT_DIR/VERSION" 2>/dev/null || echo 0.3.0)"
[ -n "$VER" ] || VER="0.3.0"
COMMIT="$(git -C "$SCRIPT_DIR" rev-parse --short HEAD 2>/dev/null || echo local)"

echo "→ 编译 peaceclaude v${VER} (${COMMIT})..."
TMP_BIN="$INSTALL_DIR/peaceclaude.new.$$"
(cd "$SCRIPT_DIR" && go build -trimpath -ldflags "-s -w -X peaceclaude/internal/version.Version=${VER} -X peaceclaude/internal/version.Commit=${COMMIT}" -o "$TMP_BIN" ./cmd/peaceclaude)
chmod 755 "$TMP_BIN"
mv -f "$TMP_BIN" "$INSTALL_DIR/peaceclaude"
for alias in pclaude peacegate pgate; do
  rm -f "$INSTALL_DIR/$alias"
  ln -sf peaceclaude "$INSTALL_DIR/$alias"
done
if [ "$(uname -s)" = "Darwin" ] && command -v xattr >/dev/null 2>&1; then
  xattr -dr com.apple.quarantine "$INSTALL_DIR/peaceclaude" 2>/dev/null || true
fi

echo "→ 运行 peaceclaude setup..."
SETUP_ARGS=()
RESTART_ARGS=()
if [ "$NO_LAUNCHD" = "1" ]; then
  SETUP_ARGS+=(--no-launchd)
  RESTART_ARGS+=(--no-launchd)
fi
if [ "$NO_APP" = "1" ]; then
  SETUP_ARGS+=(--no-app)
fi
"$INSTALL_DIR/peaceclaude" setup ${SETUP_ARGS[@]+"${SETUP_ARGS[@]}"}
echo "→ 重启本地守护网关以生效新版本..."
"$INSTALL_DIR/peaceclaude" service restart ${RESTART_ARGS[@]+"${RESTART_ARGS[@]}"}

echo ""
echo "✔ 已安装: $INSTALL_DIR/peaceclaude (别名: pclaude / peacegate / pgate)"
"$INSTALL_DIR/peaceclaude" --version
