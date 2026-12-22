#!/bin/bash
# Integration test "google": fresh stack, then go test -run '^TestGoogle' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test google
