#!/bin/bash
# ---- 飞牛打包签名（统一口径，源自父仓库 fnos-signing/README.md）----
# 有开发者证书 -> 签名打包；无证书 -> --nosign 打调试包(不能上架)；旧版 fnpack 无 cert 子命令 -> 原样构建。
fnpack_build() {
  if ! fnpack cert --help >/dev/null 2>&1; then
    fnpack build
    return
  fi
  if fnpack cert status 2>&1 | grep -qi 'not configured'; then
    echo "⚠️  本机未导入飞牛开发者证书，改用 --nosign 打调试包（此包不能提交上架）" >&2
    fnpack build --nosign
  else
    fnpack build
  fi
}


set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_DIR"

VERSION_RAW=$(awk -F'"' '/^[[:space:]]*Version[[:space:]]*= / {print $2; exit}' backend/main.go)
[ -z "$VERSION_RAW" ] && echo "❌ 无法获取版本号" && exit 1
VERSION="${VERSION_RAW#v}"
APP_NAME="techfunway-lottery"
RELEASE_DIR="release/v${VERSION}"
BUILD_TIME=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS="-X main.Version=v${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT} -s -w -buildid="
GOCACHE_DIR="${GOCACHE:-/tmp/lottery-fnos-go-cache}"
WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/lottery-fnpack.XXXXXX")
trap 'rm -rf "$WORK_DIR"' EXIT

command -v fnpack >/dev/null 2>&1 || echo "⚠️ 未找到 fnpack 命令，改用手工组装（结构与 fnpack build 产物一致）"

build_fpk_file() {
    # 优先用 fnpack CLI；没有时手工组装：app/ 打成 app.tgz（条目不带 app/ 前缀），
    # 再与其余文件按同顺序合成外层 tar.gz（fpk 格式逆向自 rental 真产物，参照 bookmarks 兜底）
    local package_dir=$1 out_file=$2
    if command -v fnpack >/dev/null 2>&1; then
        (cd "$package_dir" && fnpack_build)
        mv "$package_dir/${APP_NAME}.fpk" "$out_file"
        return
    fi
    local app_entries
    app_entries=$(ls -A "$package_dir/app")
    (cd "$package_dir/app" && COPYFILE_DISABLE=1 tar czf ../app.tgz $app_entries)
    (cd "$package_dir" && COPYFILE_DISABLE=1 tar czf fpk-outer.tar.gz \
        app.tgz cmd config ICON.PNG ICON_256.PNG manifest wizard)
    rm -f "$package_dir/app.tgz"
    mv "$package_dir/fpk-outer.tar.gz" "$out_file"
}
mkdir -p "$RELEASE_DIR"


# fnos-osmin-gate：飞牛统一网关强制要求 os_min_version ≥ 1.1.3100（2026-12-21 审核驳回，防再犯）
python3 - <<'FNOSOSMINGATE'
import re, sys
m = re.search(r'^os_min_version\s*=\s*(\S+)', open('techfunway-lottery/manifest', encoding='utf-8').read(), re.M)
v = m.group(1) if m else ''
try:
    ok = tuple(int(x) for x in v.split('.')) >= (1, 1, 3100)
except ValueError:
    ok = False
if not ok:
    sys.exit('错误：os_min_version=%s 低于统一网关要求的 1.1.3100，飞牛上架会被审核驳回' % (v or '缺失'))
FNOSOSMINGATE

echo "============================================"
echo "  仅构建飞牛 fnOS 安装包 v${VERSION}"
echo "============================================"

echo "📦 构建飞牛前端..."
rm -rf tmp/fnos-direct-web tmp/fnos-gateway-web
mkdir -p tmp/fnos-direct-web tmp/fnos-gateway-web
VITE_FNOS_APP=false VITE_BASE_PATH=/ npm --prefix frontend run build >/dev/null
cp -R frontend/dist/. tmp/fnos-direct-web/
VITE_FNOS_APP=true VITE_BASE_PATH="/app/${APP_NAME}/" npm --prefix frontend run build >/dev/null
cp -R frontend/dist/. tmp/fnos-gateway-web/

build_fnpack() {
    local arch=$1 platform=$2 label=$3
    local binary="${WORK_DIR}/lottery-linux-${arch}"
    local package_dir="${WORK_DIR}/package-${arch}"

    echo "🔨 编译 linux/${arch}..."
    (
        cd backend
        GOCACHE="$GOCACHE_DIR" CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
            go build -trimpath -ldflags="$LDFLAGS" -o "$binary" .
    )

    mkdir -p "$package_dir"
    cp -R techfunway-lottery/. "$package_dir/"
    rm -rf "$package_dir/app/server" "$package_dir/app/www"
    mkdir -p "$package_dir/app/server" "$package_dir/app/www"
    cp "$binary" "$package_dir/app/server/lottery"
    chmod +x "$package_dir/app/server/lottery"
    cp -R tmp/fnos-direct-web/. "$package_dir/app/www/"
    cp -R tmp/fnos-gateway-web/. "$package_dir/app/ui/"
    sed -e "s/^version.*/version               = ${VERSION}/" \
        -e "s/^platform.*/platform              = ${platform}/" \
        "$package_dir/manifest" > "$package_dir/manifest.tmp"
    mv "$package_dir/manifest.tmp" "$package_dir/manifest"
    find "$package_dir" -name '.DS_Store' -delete
    printf 'Lottery Assistant - fnOS\nVersion: v%s\nBuild Time: %s\nGit Commit: %s\nPlatform: %s\n' \
        "$VERSION" "$BUILD_TIME" "$GIT_COMMIT" "$platform" > "$package_dir/VERSION.txt"

    build_fpk_file "$package_dir" "$RELEASE_DIR/${APP_NAME}_v${VERSION}_${label}.fpk"
    echo "✅ ${APP_NAME}_v${VERSION}_${label}.fpk"
}

build_fnpack amd64 x86 x86
build_fnpack arm64 arm arm64

# 恢复普通二进制使用的直连版构建。
VITE_FNOS_APP=false VITE_BASE_PATH=/ npm --prefix frontend run build >/dev/null
rm -rf tmp/fnos-direct-web tmp/fnos-gateway-web

echo "✅ 飞牛安装包已输出到 ${RELEASE_DIR}/"
ls -lh "$RELEASE_DIR"/*.fpk
