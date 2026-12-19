#!/usr/bin/env bash
# Check the root module and every bundled module, even when unused by the binary.
set -euo pipefail
report=$(mktemp)
trap 'rm -f "$report"' EXIT
trivy fs --scanners vuln --offline-scan --format json -o "$report" .
jq -c '.Results[] | {Target,count:(.Vulnerabilities // [] | length)}' "$report"
jq -c '.Results[].Vulnerabilities[]? | {Severity,VulnerabilityID,PkgName,InstalledVersion,FixedVersion}' "$report"
expected=$(printf '%s\n' go.mod dependencies/openappsec.io/*/go.mod | jq -R . | jq -s 'sort')
jq -e --argjson expected "$expected" '
  ([.Results[] | select(.Type=="gomod") | .Target] | sort) == $expected and
  all(.Results[].Vulnerabilities[]?; .Severity!="MEDIUM" and .Severity!="HIGH" and .Severity!="CRITICAL")' "$report"
