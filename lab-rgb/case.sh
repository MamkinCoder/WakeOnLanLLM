#!/bin/bash
cd "$(dirname "$0")" || exit 1
case "$1" in
auto | idle | thinking | generating | completed)
  echo "$1" >state
  echo "state=$1"
  ;;
*)
  echo "usage: case.sh auto|idle|thinking|generating|completed"
  ;;
esac
