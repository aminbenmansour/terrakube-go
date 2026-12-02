#!/bin/sh
# Minimal terraform stand-in for the browser journey: it prints a marker the
# test can follow, pauses so the live stream can be observed, then finishes.
# `plan` must leave a plan file behind for the executor to archive.
echo "e2e-plan-starting $1"
sleep 8
echo "e2e-plan-finished $1"
case "$1" in
  plan) : > tfplan ;;
esac
exit 0
