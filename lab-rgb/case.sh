#!/bin/bash
cd "$(dirname "$0")" || exit 1
case "$1" in
idle | thinking | generating | completed)
  echo "$1" >state
  echo "state=$1"
  ;;
*)
  echo "usage: case.sh idle|thinking|generating|completed"
  ;;
esac
