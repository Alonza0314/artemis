#!/bin/bash
# Integration test "author": fresh stack, then go test -run '^TestAuthor' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test author
