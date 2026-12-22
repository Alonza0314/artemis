#!/bin/bash

########################################################
# Shared helpers for the integration-test scripts.
#
# Usage, in scripts/<name>.sh:
#   source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
#   run_test <name>
#
# run_test starts a fresh stack (docker-compose.yaml), waits until the
# backend answers, runs the tests named Test<Name>... in gotest/ against it
# (go test -run '^Test<Name>'), prints the container logs if the test failed,
# and always tears the stack down.
#
# Environment:
#   ARTEMIS_IMAGE        image under test (default alonza0314/artemis:test)
#   ARTEMIS_TEST_PORT    host port of the stack (default 18080)
#   ARTEMIS_TEST_HTTPS_PORT host port of Caddy's HTTPS (default 18443)
#   ARTEMIS_TEST_GOOGLE_PORT host port of the Google stand-in (default 18099)
#   ARTEMIS_WAIT_SECONDS how long to wait for the backend (default 60)
#   GO_TEST_FLAGS        extra flags for go test (default -v)
#
# Exported for the tests: ARTEMIS_BASE_URL, ARTEMIS_HTTPS_URL (through Caddy),
# ARTEMIS_GOOGLE_URL (the Google stand-in), ARTEMIS_IT_COMPOSE_FILE.
########################################################

IT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IT_COMPOSE_FILE="${IT_DIR}/docker-compose.yaml"
# for tests that drive the stack themselves (the backup test's command line
# backup and restore: docker compose stop / run / start)
export ARTEMIS_IT_COMPOSE_FILE="${IT_COMPOSE_FILE}"
IT_GOTEST_DIR="${IT_DIR}/gotest"

export ARTEMIS_IMAGE="${ARTEMIS_IMAGE:-alonza0314/artemis:test}"
export ARTEMIS_TEST_PORT="${ARTEMIS_TEST_PORT:-18080}"
export ARTEMIS_BASE_URL="http://localhost:${ARTEMIS_TEST_PORT}"
export ARTEMIS_TEST_HTTPS_PORT="${ARTEMIS_TEST_HTTPS_PORT:-18443}"
export ARTEMIS_HTTPS_URL="https://localhost:${ARTEMIS_TEST_HTTPS_PORT}"
export ARTEMIS_TEST_GOOGLE_PORT="${ARTEMIS_TEST_GOOGLE_PORT:-18099}"
export ARTEMIS_GOOGLE_URL="http://localhost:${ARTEMIS_TEST_GOOGLE_PORT}"
ARTEMIS_WAIT_SECONDS="${ARTEMIS_WAIT_SECONDS:-60}"
GO_TEST_FLAGS="${GO_TEST_FLAGS:--v}"

it_log() {
    echo "[integration-test] $*"
}

it_compose() {
    docker compose -f "${IT_COMPOSE_FILE}" "$@"
}

it_require_image() {
    if ! docker image inspect "${ARTEMIS_IMAGE}" > /dev/null 2>&1; then
        it_log "image ${ARTEMIS_IMAGE} not found; build it first: ./test.sh build"
        return 1
    fi
}

it_up() {
    it_log "starting ${ARTEMIS_IMAGE} on port ${ARTEMIS_TEST_PORT}"
    # recreate the container so every test starts with an empty database;
    # --build: the Google stand-in (mockgoogle/) is built from source
    it_compose up -d --build --force-recreate --renew-anon-volumes
}

it_down() {
    it_log "stopping the stack"
    it_compose down --volumes --remove-orphans > /dev/null 2>&1
}

it_wait_ready() {
    local deadline=$((SECONDS + ARTEMIS_WAIT_SECONDS))
    until curl -sf -o /dev/null "${ARTEMIS_BASE_URL}/"; do
        if (( SECONDS >= deadline )); then
            it_log "backend not ready after ${ARTEMIS_WAIT_SECONDS}s"
            return 1
        fi
        sleep 1
    done
    it_log "backend ready at ${ARTEMIS_BASE_URL}"
}

# account -> Account: the prefix of the area's test functions
it_test_prefix() {
    local name="$1"
    echo "Test${name^}"
}

it_go_test() {
    local prefix
    prefix="$(it_test_prefix "$1")"
    # GO_TEST_FLAGS is intentionally split into words
    # shellcheck disable=SC2086
    (cd "${IT_GOTEST_DIR}" && go test -count=1 ${GO_TEST_FLAGS} -run "^${prefix}" .)
}

run_test() {
    local name="$1"
    local rc=0

    # go test -run silently passes when nothing matches, so check first
    local prefix
    prefix="$(it_test_prefix "${name}")"
    if ! grep -qs "^func ${prefix}" "${IT_GOTEST_DIR}"/*_test.go; then
        it_log "no Go tests for '${name}' (expected func ${prefix}... in ${IT_GOTEST_DIR})"
        return 1
    fi
    it_require_image || return 1

    # tear down on any exit, including Ctrl-C
    trap it_down EXIT
    it_down

    it_log "===== ${name} ====="
    if it_up && it_wait_ready; then
        it_go_test "${name}" || rc=$?
    else
        rc=1
    fi

    if [ "${rc}" -ne 0 ]; then
        it_log "${name} FAILED; container logs:"
        it_compose logs --no-color artemis caddy || true
    else
        it_log "${name} passed"
    fi

    it_down
    trap - EXIT
    return "${rc}"
}
