#!/usr/bin/env bash
# share-keepalive.sh — 给 bash start.sh --share 套一层自愈循环。
#
# 为什么需要：start.sh 建好隧道后就 wait 隧道进程，隧道一断（localhost.run 匿名
# 会话几分钟就掉）整个服务跟着退出。本脚本负责重新拉起来，并把当前公网域名
# 写到一个固定位置，省得每次去翻 /tmp 日志。
#
# 用法：bash share-keepalive.sh
# 当前域名：backend/var/share-url.txt
# 运行日志：backend/var/share.log

set -u
PROJ="$(cd "$(dirname "$0")" && pwd)"
LOGF="$PROJ/backend/var/share.log"
URLFILE="$PROJ/backend/var/share-url.txt"
TUNNEL="${TUNNEL_PROVIDER:-ssh}"

mkdir -p "$PROJ/backend/var"

extract_url() {
  grep -oE 'https://[a-z0-9]+\.(app\.lhr\.life|localhost\.run|trycloudflare\.com)' "$1" 2>/dev/null \
    | grep -vE '//(admin|docs|www)\.' \
    | tail -1
}

while true; do
  : >"$LOGF"
  echo "[keepalive] $(date '+%F %T') 启动 share 模式（--tunnel $TUNNEL）"

  # stdbuf 让 start.sh 的输出实时落到日志，否则管道缓冲会让我们看不到域名
  stdbuf -oL -eL bash "$PROJ/start.sh" --share --tunnel "$TUNNEL" >>"$LOGF" 2>&1 &
  pid=$!

  # 等域名出现（最多 150 秒），拿到就写文件
  url=''
  for _ in $(seq 1 150); do
    url=$(extract_url "$LOGF")
    if [ -n "$url" ]; then
      printf '%s\n' "$url" >"$URLFILE"
      echo "[keepalive] $(date '+%F %T') 公网地址 $url"
      break
    fi
    kill -0 "$pid" 2>/dev/null || break
    sleep 1
  done
  [ -z "$url" ] && echo "[keepalive] $(date '+%F %T') 这次没拿到域名，看 $LOGF"

  wait "$pid"
  echo "[keepalive] $(date '+%F %T') 服务退出（隧道掉了或出错），3 秒后重连"
  sleep 3
done
