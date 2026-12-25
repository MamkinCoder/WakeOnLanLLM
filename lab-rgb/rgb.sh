#!/bin/bash
cd "$(dirname "$0")" || exit 1
case "$1" in
start)
  pkill -f "bin/python effects/" 2>/dev/null
  sleep 1
  nohup openrgb --noautoconnect --server --server-host 127.0.0.1 --server-port 6742 </dev/null >/tmp/openrgb-server.log 2>&1 &
  sleep 3
  nohup "$HOME/.venvs/lab-rgb/bin/python" "effects/$2.py" > "/tmp/lab-rgb-$2.log" 2>&1 &
  echo "started $2 pid $!"
  ;;
stop)
  pkill -f "bin/python effects/" && echo stopped || echo not-running
  ;;
log)
  tail -n 30 "/tmp/lab-rgb-$2.log"
  ;;
esac
