#!/bin/bash
# Integration test "comments": fresh stack, then go test -run '^TestComments' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test comments
