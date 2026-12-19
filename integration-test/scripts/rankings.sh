#!/bin/bash
# Integration test "rankings": fresh stack, then go test -run '^TestRankings' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test rankings
