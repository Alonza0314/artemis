#!/bin/bash
# Integration test "explore": fresh stack, then go test -run '^TestExplore' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test explore
