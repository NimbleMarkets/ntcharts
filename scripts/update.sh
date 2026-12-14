#!/usr/bin/env bash
# Update external dependencies across all workspace modules against sibling
# source, including between releases when nested modules require an upcoming tag.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
ROOT=$PWD
SCRATCH=$(mktemp -d "${TMPDIR:-/tmp}/ntcharts-update.XXXXXX")
trap 'rm -rf "$SCRATCH"' EXIT
for dir in . picture/chartpicture spec/echarts examples examples/shaders cmd; do
	(
		cd "$ROOT/$dir"
		cp go.mod "$SCRATCH/go.mod"
		cp go.sum "$SCRATCH/go.sum"
		export GOWORK=off
		go mod edit -modfile="$SCRATCH/go.mod" \
			-replace="github.com/NimbleMarkets/ntcharts/v2=$ROOT" \
			-replace="github.com/NimbleMarkets/ntcharts/picture/chartpicture/v2=$ROOT/picture/chartpicture" \
			-replace="github.com/NimbleMarkets/ntcharts/spec/echarts/v2=$ROOT/spec/echarts"
		go get -modfile="$SCRATCH/go.mod" -t -u ./...
		if grep -q '^tool ' "$SCRATCH/go.mod"; then
			go get -modfile="$SCRATCH/go.mod" -u tool
		fi
		go mod edit -modfile="$SCRATCH/go.mod" \
			-dropreplace=github.com/NimbleMarkets/ntcharts/v2 \
			-dropreplace=github.com/NimbleMarkets/ntcharts/picture/chartpicture/v2 \
			-dropreplace=github.com/NimbleMarkets/ntcharts/spec/echarts/v2
		cp "$SCRATCH/go.mod" go.mod
	)
done
./scripts/tidy.sh
go work use
