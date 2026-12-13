#!/bin/bash
# Integration test "stats": fresh stack, then go test -run '^TestStats' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test stats
