#!/usr/bin/env bash
# 生产环境部署：拉取最新代码后，按 frontend/、backend/ 下的变更选择性编译；
# 若本次未拉取到任何新提交（已与远端一致），则默认编译前端与后端。
#
# 编译后端成功后可选：安装到 systemd ExecStart 路径并启停服务（需 sudo）。
# 若仓库根目录为 /var/projects/crypto 且未在环境中设置下列变量，则默认：
#   DEPLOY_SYSTEMD_UNIT=crypto-backend
#   DEPLOY_BACKEND_INSTALL_TO=$ROOT/backend/app
# 其它路径不设默认，避免误操作本机 systemd；需要时可自行 export 上述变量。
# 在默认主机上要「只编译不启停」：export DEPLOY_SYSTEMD_UNIT= 后执行 ./deploy.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

# 仅当变量「未设置」时才填默认（已设为包括空字符串则不再覆盖；兼容 bash 3.2）
if [[ "$ROOT" == "/var/projects/crypto" ]]; then
  case ${DEPLOY_SYSTEMD_UNIT+x} in x) ;; *) DEPLOY_SYSTEMD_UNIT=crypto-backend ;; esac
  case ${DEPLOY_BACKEND_INSTALL_TO+x} in x) ;; *) DEPLOY_BACKEND_INSTALL_TO="${ROOT}/backend/app" ;; esac
fi

log() { echo "[deploy] $*"; }
err() { echo "[deploy] 错误: $*" >&2; }

if ! git rev-parse --git-dir >/dev/null 2>&1; then
  err "当前目录不是 Git 仓库。"
  exit 1
fi

command -v git >/dev/null || { err "未找到 git"; exit 1; }

OLD_HEAD="$(git rev-parse HEAD)"

log "git pull --ff-only ..."
git pull --ff-only

NEW_HEAD="$(git rev-parse HEAD)"

build_fe=false
build_be=false

if [[ "$OLD_HEAD" == "$NEW_HEAD" ]]; then
  log "未拉取到新提交，默认编译前端与后端。"
  build_fe=true
  build_be=true
else
  fe_hit=false
  be_hit=false
  while IFS= read -r f; do
    [[ -z "$f" ]] && continue
    case "$f" in
      frontend/*) fe_hit=true ;;
      backend/*)  be_hit=true ;;
    esac
  done < <(git diff --name-only "$OLD_HEAD" "$NEW_HEAD")

  if $fe_hit; then
    build_fe=true
    log "检测到 frontend/ 变更，将编译前端。"
  fi
  if $be_hit; then
    build_be=true
    log "检测到 backend/ 变更，将编译后端。"
  fi
  if ! $fe_hit && ! $be_hit; then
    log "变更不在 frontend/ 或 backend/ 下，默认编译前端与后端。"
    build_fe=true
    build_be=true
  fi
fi

if $build_be; then
  command -v go >/dev/null || { err "编译后端需要 go"; exit 1; }
  log "编译后端 ..."
  mkdir -p "$ROOT/backend/bin"
  (cd "$ROOT/backend" && go build -o bin/app ./cmd/app)
  BE_BIN="$ROOT/backend/bin/app"
  if [[ -n "${DEPLOY_SYSTEMD_UNIT:-}" ]]; then
    command -v systemctl >/dev/null || { err "已设置 DEPLOY_SYSTEMD_UNIT 但未找到 systemctl"; exit 1; }
    unit="$DEPLOY_SYSTEMD_UNIT"
    if [[ -n "${DEPLOY_BACKEND_INSTALL_TO:-}" ]]; then
      log "停止服务、安装二进制到 $DEPLOY_BACKEND_INSTALL_TO 并启动 …"
      sudo systemctl stop "$unit"
      sudo install -m 0755 "$BE_BIN" "$DEPLOY_BACKEND_INSTALL_TO"
      sudo systemctl start "$unit"
    else
      log "重启 systemd: $unit"
      log "提示: 若该 unit 的 ExecStart 不是 $BE_BIN，新代码不会生效，请设置 DEPLOY_BACKEND_INSTALL_TO 为与 ExecStart 一致的路径。"
      sudo systemctl restart "$unit"
    fi
    for _ in 1 2 3 4 5 6 7 8 9 10; do
      if sudo systemctl is-active --quiet "$unit"; then
        log "服务已 active: $unit"
        break
      fi
      sleep 0.5
    done
    if ! sudo systemctl is-active --quiet "$unit"; then
      err "服务未处于 active: $unit"
      sudo systemctl --no-pager -l status "$unit" || true
      exit 1
    fi
  fi
fi

if $build_fe; then
  command -v npm >/dev/null || { err "编译前端需要 npm"; exit 1; }
  log "编译前端 ..."
  cd "$ROOT/frontend"
  if [[ -f package-lock.json ]]; then
    npm ci
  else
    npm install
  fi
  NODE_OPTIONS="${NODE_OPTIONS:---max-old-space-size=1536}" npm run build
  cd "$ROOT"
fi

log "完成。"
