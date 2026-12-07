#!/usr/bin/env bash
# 英语时态训练 —— 启动整个项目（前端 + 后端一次搞定）。
#
#   bash start.sh                 必要时构建前端、编译后端，然后起服务
#   bash start.sh --rebuild       强制重建前端和后端（改了代码又没自动识别出来时用）
#   bash start.sh --skip-build    完全不构建，直接跑现有的 web/dist + 后端二进制
#   bash start.sh --open          起来后自动打开浏览器
#   bash start.sh --port 8788     换端口（等价 API_PORT=8788）
#   bash start.sh --host 0.0.0.0  监听所有网卡（手机同网访问）
#   bash start.sh --share         顺手开个临时公网域名（Cloudflare trycloudflare.com）
#   bash start.sh --share --tunnel ssh   临时域名改用 localhost.run（CF 限流时的手动兜底）
#
# 临时公网域名：cloudflared 快速隧道，域名形如 https://xxx-yyy.trycloudflare.com，
# 进程一停就失效、每次都不一样，不需要 Cloudflare 账号。固定用 --protocol http2
# （默认的 QUIC 走 UDP 7844，很多网络直接拦）；分配域名偶尔被 429 限流，会自动重试 5 次，
# 全部失败才退到 localhost.run（lhr.life 域名），要禁用兜底加 --no-fallback。
# 注意：隧道是明文暴露，/api/* 没有任何鉴权。
#
# 跑在哪：必须在 Linux 里跑（node_modules 是 Linux 版，后端也用 Linux 侧 Go 编译）。
# 在 Windows 的 Git Bash 里敲，脚本会自动转发进 WSL；WSL2 有 localhost 端口映射，
# Windows 浏览器直接开 http://127.0.0.1:8787 就行。
#
# 只做「跑起来」这一件事。开发 / 构建 / 测试 / 交叉编译等仍在 run.sh。
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
WEB="$ROOT/web"
API_PORT=${API_PORT:-8787}
HOST=${TT_HOST:-127.0.0.1}
FORCE_BUILD=0
SKIP_BUILD=0
OPEN=0
SHARE=0
TUNNEL_PROVIDER=cf
NO_FALLBACK=0

# ---------- 输出 ----------
if [ -t 1 ]; then
  C_CYAN=$'\033[36m'; C_GREEN=$'\033[32m'; C_YELLOW=$'\033[33m'; C_RED=$'\033[31m'; C_OFF=$'\033[0m'
else
  C_CYAN=''; C_GREEN=''; C_YELLOW=''; C_RED=''; C_OFF=''
fi
say()  { printf '%s→ %s%s\n' "$C_CYAN" "$*" "$C_OFF"; }
ok()   { printf '%s✓ %s%s\n' "$C_GREEN" "$*" "$C_OFF"; }
warn() { printf '%s! %s%s\n' "$C_YELLOW" "$*" "$C_OFF"; }
die()  { printf '%s✗ %s%s\n' "$C_RED" "$*" "$C_OFF" >&2; exit 1; }

usage() {
  cat <<'EOF'
用法：bash start.sh [选项]

把整个项目跑起来：必要时构建前端（web/dist）、编译后端，然后由后端同时托管页面和 API。

  -h, --help        显示这段帮助
      --rebuild     强制重新构建前端和后端
      --skip-build  不构建，直接用现有的 web/dist 和 backend/bin/tt-server
      --open        启动后自动打开浏览器
      --port N      API / 页面端口（默认 8787，等价 API_PORT=N）
      --host H      监听地址（默认 127.0.0.1；手机同网访问用 0.0.0.0）
      --share       顺手开个临时公网域名（Cloudflare 快速隧道，trycloudflare.com）
      --tunnel P    临时域名走哪个通道：cf（默认）| ssh（localhost.run）
      --no-fallback CF 要不到域名时不自动退到 localhost.run

环境变量：API_PORT=8787  TT_HOST=127.0.0.1
跑在哪：在 WSL 里跑；从 Windows 的 Git Bash 敲会自动转发进去。

临时域名：进程停掉即失效、每次启动都不一样、不需要账号；/api/* 无鉴权，别放敏感数据。
服务已经在跑时再敲 --share，只补一条隧道，不会重启服务。
EOF
}

# ---------- 参数 ----------
ORIG_ARGS=("$@")
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help) usage; exit 0 ;;
    --rebuild) FORCE_BUILD=1 ;;
    --skip-build) SKIP_BUILD=1 ;;
    --open) OPEN=1 ;;
    --port)
      [ $# -ge 2 ] || die '--port 需要一个端口号'
      API_PORT=$2; shift ;;
    --port=*) API_PORT=${1#--port=} ;;
    --host)
      [ $# -ge 2 ] || die '--host 需要一个地址'
      HOST=$2; shift ;;
    --host=*) HOST=${1#--host=} ;;
    --share) SHARE=1 ;;
    --tunnel)
      [ $# -ge 2 ] || die '--tunnel 需要 cf 或 ssh'
      TUNNEL_PROVIDER=$2; shift ;;
    --tunnel=*) TUNNEL_PROVIDER=${1#--tunnel=} ;;
    --no-fallback) NO_FALLBACK=1 ;;
    *) usage; die "不认识的参数：$1" ;;
  esac
  shift
done

API_PORT=$(printf '%s' "$API_PORT" | tr -d ' ')
case "$API_PORT" in
  '' | *[!0-9]*) die "端口不合法：$API_PORT" ;;
esac
case "$TUNNEL_PROVIDER" in
  cf | ssh) ;;
  *) die "临时域名通道只支持 cf / ssh，给的是：$TUNNEL_PROVIDER" ;;
esac

# ---------- 环境探测 ----------
is_wsl() {
  [ -n "${WSL_DISTRO_NAME:-}" ] && return 0
  [ -r /proc/version ] && grep -qiE 'microsoft|WSL' /proc/version 2>/dev/null && return 0
  return 1
}

is_windows_shell() {
  case "$(uname -s 2>/dev/null)" in
    MINGW* | MSYS* | CYGWIN*) return 0 ;;
  esac
  return 1
}

if ! is_wsl && command -v wsl.exe >/dev/null 2>&1; then
  win_dir=$(cygpath -w "$ROOT" 2>/dev/null || printf '%s' "$ROOT")
  quoted=''
  for a in "${ORIG_ARGS[@]}"; do quoted="$quoted $(printf '%q' "$a")"; done
  envs=" API_PORT=$(printf '%q' "$API_PORT") TT_HOST=$(printf '%q' "$HOST")"
  say '转发到 WSL 执行（Windows 原生跑不了 Linux 版 node_modules）'
  set +e
  WSL_UTF8=1 wsl.exe --cd "$win_dir" -- bash -lc "START_SH_FORWARDED=1${envs} bash ./start.sh${quoted}" \
    2> >(grep -v 'localhost 代理配置' >&2)
  code=$?
  set -e
  exit "$code"
fi

# ---------- 工具 ----------
need_node() {
  command -v node >/dev/null 2>&1 || die '找不到 node。先装 Node 20+（WSL 内推荐 nvm）'
  command -v npm >/dev/null 2>&1 || die '找不到 npm'
}

need_go() {
  command -v go >/dev/null 2>&1 || die '找不到 go。后端需要 Go 1.22+'
}

port_busy() {
  ( exec 3<>"/dev/tcp/127.0.0.1/$1" ) 2>/dev/null
}

http_ok() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsS -m 1 -o /dev/null "$1" 2>/dev/null
  else
    node -e 'fetch(process.argv[1]).then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))' "$1" 2>/dev/null
  fi
}

wait_http() {
  local url=$1 i=0
  while [ "$i" -lt 80 ]; do
    http_ok "$url" && return 0
    i=$((i + 1))
    sleep 0.25
  done
  return 1
}

# 任何输入文件比 $1 新 → 需要重建
stale() {
  local ref=$1; shift
  [ -f "$ref" ] || return 0
  [ -n "$(find "$@" -type f -newer "$ref" -print -quit 2>/dev/null || true)" ]
}

open_url() {
  local url=$1
  if command -v wslview >/dev/null 2>&1; then
    wslview "$url" >/dev/null 2>&1 &
  elif command -v cmd.exe >/dev/null 2>&1; then
    cmd.exe /c start "" "$url" >/dev/null 2>&1 &
  elif command -v powershell.exe >/dev/null 2>&1; then
    powershell.exe -NoProfile -Command "Start-Process '$url'" >/dev/null 2>&1 &
  elif command -v xdg-open >/dev/null 2>&1; then
    xdg-open "$url" >/dev/null 2>&1 &
  else
    warn '没有可用的浏览器启动器，手动打开上面的地址'
  fi
}

# ---------- 临时公网域名 ----------
TUNNEL_PID=''
TUNNEL_LOG=''
TUNNEL_NOTE=''
SHARE_URL=''

find_cloudflared() {
  command -v cloudflared 2>/dev/null && return 0
  local p
  for p in "$HOME/.local/bin/cloudflared" /usr/local/bin/cloudflared /usr/bin/cloudflared; do
    [ -x "$p" ] && { printf '%s\n' "$p"; return 0; }
  done
  return 1
}

# 盯日志等公网地址冒出来，最多 40 秒；隧道进程先死就立刻返回失败。$1=日志 $2=匹配正则
# 注意：localhost.run 的欢迎语里有 https://admin.localhost.run，必须排掉，否则会把管理后台当成域名。
wait_for_url() {
  local log=$1 re=$2 i=0
  while [ "$i" -lt 80 ]; do
    SHARE_URL=$(grep -oE "$re" "$log" 2>/dev/null |
      grep -vE '//(admin|docs|www)\.' |
      head -1 || true)
    [ -n "$SHARE_URL" ] && return 0
    kill -0 "$TUNNEL_PID" 2>/dev/null || return 1
    i=$((i + 1))
    sleep 0.5
  done
  return 1
}

# 一句话说明这次 CF 为什么没成，报错信息尽量保留原始行
cf_reason() {
  local log=$1
  if grep -q '429' "$log" 2>/dev/null; then
    printf '%s' 'Cloudflare 限流 429（quick tunnel 按出口 IP 限流，随机命中）'
  elif grep -q 'no more connections active' "$log" 2>/dev/null; then
    printf '%s' '边缘连接全断（UDP 7844 被拦？已强制 http2 仍然失败）'
  elif grep -qiE 'failed|error' "$log" 2>/dev/null; then
    printf 'cloudflared 报错：%s' "$(grep -iE 'failed|error' "$log" | head -1 | cut -c1-120)"
  else
    printf '%s' '40 秒内没拿到域名'
  fi
}

# Cloudflare 快速隧道：无需账号，域名形如 https://xxx-yyy.trycloudflare.com
#
# 两个坑，都不是配置问题：
#   1) 分配域名时常随机回 429（Tunnelstore request failed），重试几次就有；
#   2) 默认走 QUIC（UDP 7844），这网络直接被拦，必须 --protocol http2 走 TCP 443。
# 所以这里「重试分配 + 等 Registered tunnel connection」，两次都成立才算成功——只拿到域名
# 但边缘没注册，那个域名是死的。
start_cf_tunnel() {
  local cf log attempt i
  cf=$(find_cloudflared) || { TUNNEL_NOTE='没装 cloudflared'; return 1; }
  say "开隧道（Cloudflare 快速隧道，http2）→ $URL"
  for attempt in 1 2 3 4 5; do
    log=$(mktemp "${TMPDIR:-/tmp}/tt-cf.XXXXXX")
    TUNNEL_LOG=$log
    "$cf" tunnel --url "$URL" --no-autoupdate --protocol http2 >"$log" 2>&1 &
    TUNNEL_PID=$!

    if ! wait_for_url "$log" 'https://[a-z0-9-]+\.trycloudflare\.com'; then
      TUNNEL_NOTE=$(cf_reason "$log")
      kill "$TUNNEL_PID" 2>/dev/null || true
      wait "$TUNNEL_PID" 2>/dev/null || true
      TUNNEL_PID=''
      rm -f "$log" 2>/dev/null || true
      TUNNEL_LOG=''
      if [ "$attempt" -lt 5 ]; then
        warn "第 $attempt 次没分到域名：$TUNNEL_NOTE，重试"
        sleep 3
        continue
      fi
      return 1
    fi

    # 域名到手，还要等 Cloudflare 边缘真的连上，否则域名指向空气
    i=0
    while [ "$i" -lt 40 ]; do
      if grep -q 'Registered tunnel connection' "$log" 2>/dev/null; then
        return 0
      fi
      kill -0 "$TUNNEL_PID" 2>/dev/null || break
      i=$((i + 1))
      sleep 0.5
    done
    TUNNEL_NOTE=$(cf_reason "$log")
    kill "$TUNNEL_PID" 2>/dev/null || true
    wait "$TUNNEL_PID" 2>/dev/null || true
    TUNNEL_PID=''
    return 1
  done
  return 1
}

# 兜底：localhost.run 免费 ssh 反向隧道，域名形如 https://xxx.app.lhr.life
start_ssh_tunnel() {
  local log
  command -v ssh >/dev/null 2>&1 || { TUNNEL_NOTE='没装 ssh 客户端'; return 1; }
  log=$(mktemp "${TMPDIR:-/tmp}/tt-ssh.XXXXXX")
  TUNNEL_LOG=$log
  say "开隧道（localhost.run / ssh -R）→ $URL"
  ssh -T -n \
    -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
    -o ServerAliveInterval=20 -o ExitOnForwardFailure=yes \
    -R "80:localhost:$API_PORT" nokey@localhost.run >"$log" 2>&1 &
  TUNNEL_PID=$!
  if wait_for_url "$log" 'https://[a-z0-9]+\.(app\.lhr\.life|localhost\.run)'; then
    return 0
  fi
  TUNNEL_NOTE="localhost.run 没给出域名：$(tail -1 "$log" 2>/dev/null | cut -c1-120)"
  kill "$TUNNEL_PID" 2>/dev/null || true
  TUNNEL_PID=''
  return 1
}

start_tunnel() {
  if [ "$TUNNEL_PROVIDER" = cf ]; then
    start_cf_tunnel && return 0
    warn "Cloudflare 临时域名没拿到：$TUNNEL_NOTE"
    [ "$NO_FALLBACK" = 1 ] && return 1
    warn '退到 localhost.run 兜底（域名不是 Cloudflare 的）'
    start_ssh_tunnel && return 0
    warn "兜底隧道也没建成：$TUNNEL_NOTE"
    return 1
  fi
  start_ssh_tunnel && return 0
  warn "localhost.run 隧道没建成：$TUNNEL_NOTE"
  return 1
}

share_report() {
  printf '\n'
  ok "公网地址：$SHARE_URL"
  printf '   %s\n' "$SHARE_URL"
  warn '临时域名：进程一停就失效，每次启动都不一样'
  warn '没有鉴权：拿到链接的人都能读题库、写练习记录（记录仍落在 backend/var/practice.json）'
  printf '\n'
}

cleanup() {
  [ -n "${TUNNEL_PID:-}" ] && kill "$TUNNEL_PID" 2>/dev/null || true
  [ -n "${API_PID:-}" ] && kill "$API_PID" 2>/dev/null || true
  [ -n "${TUNNEL_LOG:-}" ] && rm -f "$TUNNEL_LOG" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

# ---------- 1. 端口 / 已在跑 ----------
URL="http://127.0.0.1:$API_PORT"
if port_busy "$API_PORT"; then
  if http_ok "$URL/api/health"; then
    ok "服务已经在跑：$URL"
    if [ "$FORCE_BUILD" = 1 ]; then
      warn '这次要重建，但端口被占用；先停掉旧进程（Ctrl+C），再执行一次 bash start.sh'
      exit 1
    fi
    if [ "$SHARE" = 1 ]; then
      start_tunnel || die "隧道没建成（$TUNNEL_NOTE）。本地照旧可用：$URL"
      share_report
      [ "$OPEN" = 1 ] && open_url "$SHARE_URL"
      wait "$TUNNEL_PID"
      exit 0
    fi
    [ "$OPEN" = 1 ] && open_url "$URL"
    exit 0
  fi
  die "端口 $API_PORT 被别的程序占用。换一个：bash start.sh --port 8788"
fi

ADDR="$HOST:$API_PORT"
SRV="$ROOT/backend/bin/tt-server"
DATA="$ROOT/backend/var/practice.json"

# ---------- 2. 构建前端 ----------
if [ "$SKIP_BUILD" = 1 ]; then
  [ -f "$WEB/dist/index.html" ] || die '没有 web/dist，--skip-build 跑不了。去掉该参数重试'
  say '跳过前端构建（--skip-build）'
else
  need_node
  [ -d "$WEB/node_modules" ] || { say '首次运行：安装前端依赖（约半分钟）'; ( cd "$WEB" && npm install --no-fund --no-audit ); ok '依赖装好了'; }
  if [ "$FORCE_BUILD" = 1 ] || stale "$WEB/dist/index.html" "$WEB/src" "$WEB/index.html" "$WEB/package.json" "$WEB/package-lock.json" "$WEB/vite.config.ts" "$WEB/tsconfig.json"; then
    say '构建前端（类型检查 + vite build）'
    ( cd "$WEB" && npm run build )
    ok '前端就绪：web/dist'
  else
    say '前端没有改动，沿用 web/dist'
  fi
fi

# ---------- 3. 编译后端 ----------
if [ "$SKIP_BUILD" = 1 ] && [ -x "$SRV" ]; then
  say '跳过后端编译（--skip-build）'
else
  need_go
  if [ "$FORCE_BUILD" = 1 ] || [ ! -x "$SRV" ] || stale "$SRV" "$ROOT/backend/cmd" "$ROOT/backend/internal" "$ROOT/backend/go.mod"; then
    say '编译后端 → backend/bin/tt-server'
    ( cd "$ROOT/backend" && go build -o bin/tt-server ./cmd/server )
    ok '后端就绪'
  else
    say '后端没有改动，沿用 backend/bin/tt-server'
  fi
fi

[ -f "$ROOT/data/meta.json" ] || warn 'data/meta.json 不存在，后端会因题库加载失败退出'
mkdir -p "$ROOT/backend/var"

# ---------- 4. 起服务 ----------
say "启动 ${URL} （Ctrl+C 停止）"
warn '页面和 API 都在这个进程里；题库来自 data/，记录写到 backend/var/practice.json'

( cd "$ROOT/backend" && exec "$SRV" -addr "$ADDR" -data var/practice.json -web "$WEB/dist" -bank "$ROOT/data" ) &
API_PID=$!

if wait_http "$URL/api/health"; then
  ok "已就绪：$URL"
else
  kill "$API_PID" 2>/dev/null || true
  die "后端没起来（$URL/api/health 无响应），看上面的日志"
fi

[ "$SHARE" = 1 ] || {
  [ "$OPEN" = 1 ] && open_url "$URL"
  wait "$API_PID"
  exit 0
}

# 要分享：隧道起得来就一并盯着，隧道死了就收摊（公网地址已经没意义）
if ! start_tunnel; then
  warn "隧道没建成（$TUNNEL_NOTE）；后端继续在本地跑：$URL"
  [ "$OPEN" = 1 ] && open_url "$URL"
  wait "$API_PID"
  exit 1
fi

share_report
[ "$OPEN" = 1 ] && open_url "$SHARE_URL"
ok '按 Ctrl+C 同时停掉隧道和后端'
wait -n "$TUNNEL_PID" "$API_PID" 2>/dev/null || true
warn '隧道或后端已退出，一起收摊'
