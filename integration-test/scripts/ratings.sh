#!/bin/bash
# Integration test "ratings": fresh stack, then go test -run '^TestRatings' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test ratings
