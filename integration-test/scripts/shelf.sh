#!/bin/bash
# Integration test "shelf": fresh stack, then go test -run '^TestShelf' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test shelf
