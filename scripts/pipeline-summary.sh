#!/usr/bin/env bash
# Write a Markdown summary of the current pipeline run: commit, run link,
# per-job results and durations (from the GitHub API), test counts, and
# coverage. Outside GitHub Actions it notes that the build was local.
#
# usage: pipeline-summary.sh <evidence-dir>
#   reads <evidence-dir>/tests/*.xml and coverage-summary.txt if present
set -euo pipefail

evidence="${1:?usage: $0 <evidence-dir>}"
commit="$(git rev-parse HEAD)"
# The tag that triggered the run; locally, the highest tag on HEAD (final
# releases above their pre-releases), as in the Makefile's RELEASE_TAG.
if [ "${GITHUB_REF_TYPE:-}" = tag ]; then
	tag="$GITHUB_REF_NAME"
else
	tag="$(git -c versionsort.suffix=- tag --points-at HEAD --sort=-version:refname 'v*' | head -n1)"
	tag="${tag:-(untagged)}"
fi

{
	echo "# Pipeline summary"
	echo
	echo "| | |"
	echo "|---|---|"
	echo "| Version tag | \`$tag\` |"
	echo "| Commit | \`$commit\` |"
	echo "| Generated | $(date -u +%Y-%m-%dT%H:%M:%SZ) |"

	if [ -n "${GITHUB_RUN_ID:-}" ]; then
		run_url="${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}/actions/runs/${GITHUB_RUN_ID}"
		echo "| Workflow run | [$GITHUB_RUN_ID]($run_url) (attempt ${GITHUB_RUN_ATTEMPT:-1}) |"
		echo "| Triggered by | \`$GITHUB_EVENT_NAME\` on \`$GITHUB_REF\` |"
		echo
		echo "## Jobs"
		echo
		echo "| Job | Result | Duration |"
		echo "|---|---|---|"
		gh api --paginate "repos/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID/jobs" --jq '
			.jobs[] |
			[ .name,
			  (.conclusion // .status),
			  (if .completed_at and .started_at then
			     ((.completed_at | fromdateiso8601) - (.started_at | fromdateiso8601) | tostring) + "s"
			   else "running" end)
			] | "| " + join(" | ") + " |"'
		echo
		echo "This job (the delivery tarball) is still running when the summary is written."
	else
		echo "| Workflow run | local build (\`make dist\`), not GitHub Actions |"
	fi

	echo
	echo "## Tests"
	echo
	shopt -s nullglob
	reports=("$evidence"/tests/junit-*.xml)
	if [ ${#reports[@]} -gt 0 ]; then
		echo "| Report | Tests | Failures | Errors | Skipped |"
		echo "|---|---|---|---|---|"
		for f in "${reports[@]}"; do
			# gotestsum writes totals on the root <testsuites> element.
			attrs="$(grep -m1 -o '<testsuites[^>]*>' "$f" || true)"
			get() {
				local v
				v="$(sed -n "s/.* $1=\"\\([0-9]*\\)\".*/\\1/p" <<<"$attrs")"
				echo "${v:-0}"
			}
			echo "| $(basename "$f") | $(get tests) | $(get failures) | $(get errors) | $(get skipped) |"
		done
	else
		echo "No JUnit reports found."
	fi

	if [ -f "$evidence/tests/coverage-summary.txt" ]; then
		echo
		echo "Unit test coverage of \`internal/\`: **$(awk '/^total:/ {print $NF}' "$evidence/tests/coverage-summary.txt")** (gate: 85%)."
	fi

	if compgen -G "$evidence/install-tests/*.log" >/dev/null; then
		echo
		echo "## Package install tests"
		echo
		for f in "$evidence"/install-tests/*.log; do
			result="$(grep -E '^(PASS|FAIL)' "$f" | tail -1 || true)"
			echo "- ${result:-no result in $(basename "$f")}"
		done
	fi
} >"$evidence/pipeline-summary.md"

echo "wrote $evidence/pipeline-summary.md"
