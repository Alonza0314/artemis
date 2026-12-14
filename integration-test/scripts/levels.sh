#!/bin/bash
# Integration test "levels": fresh stack, then go test -run '^TestLevels' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test levels
