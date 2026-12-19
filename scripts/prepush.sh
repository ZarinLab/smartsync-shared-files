#!/bin/sh
# Retain the existing hook path for local checkouts.
set -eu
exec "$(dirname "$0")/check.sh"
