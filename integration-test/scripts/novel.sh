#!/bin/bash
# Integration test "novel": fresh stack, then go test -run '^TestNovel' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test novel
