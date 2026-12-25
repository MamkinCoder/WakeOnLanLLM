#!/bin/bash
cd "$(dirname "$0")" || exit 1
case "$1" in
start)
  pkill -f "bin/python effects/$2.py" 2>/dev/null
  sleep 1
  if ! pgrep -f "openrgb.*--server" >/dev/null; then
    nohup openrgb --noautoconnect --server --server-host 127.0.0.1 --server-port 6742 </dev/null >/tmp/openrgb-server.log 2>&1 &
    sleep 3
  fi
  nohup "$HOME/.venvs/lab-rgb/bin/python" "effects/$2.py" > "/tmp/lab-rgb-$2.log" 2>&1 &
  echo "started $2 pid $!"
  ;;
stop)
  if [ -n "$2" ]; then
    pkill -f "bin/python effects/$2.py" && echo "stopped $2" || echo "$2 not-running"
  else
    pkill -f "bin/python effects/" && echo stopped || echo not-running
  fi
  ;;
log)
  tail -n 30 "/tmp/lab-rgb-$2.log"
  ;;
esac
