#!/bin/sh
# The checks of this repository. CI and agent-orchestrator call the same script.
set -eu
cd "$(dirname "$0")/.."
case "${1:-}" in
go)
	unformatted=$(gofmt -l ./*.go)
	[ -z "$unformatted" ] || { echo "not formatted: $unformatted" >&2; exit 1; }
	go vet .
	go test .
	;;
docs)
	# README.md names the entry point of every function.
	missing=0
	for name in $(sed -n 's/.*functions\.HTTP("\([A-Za-z0-9]*\)".*/\1/p' ./*.go); do
		grep -q "\`$name\`" README.md || { echo "README.md does not name the entry point \`$name\`" >&2; missing=1; }
	done
	exit "$missing"
	;;
*)
	echo "usage: $0 go|docs" >&2
	exit 2
	;;
esac
