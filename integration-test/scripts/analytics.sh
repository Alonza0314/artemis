#!/bin/bash
# Integration test "analytics": fresh stack, then go test -run '^TestAnalytics' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test analytics
