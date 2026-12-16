#!/usr/bin/env bash
# Checks the API contract version against the latest released api-v* tag.
set -euo pipefail

spec=api/openapi.yaml
spec_version=$(sed -n 's/^  version: *//p' "$spec" | head -1)
pkg_version=$(sed -n 's/^  "version": *"\([^"]*\)".*/\1/p' package.json | head -1)

if [[ "$spec_version" != "$pkg_version" ]]; then
  echo "Version mismatch: openapi.yaml says $spec_version, package.json says $pkg_version. Make them the same."
  exit 1
fi

last_tag=$(git tag --list 'api-v*' --sort=-v:refname | head -1)
if [[ -z "$last_tag" ]]; then
  echo "No api-v* tag yet, skipping. ($spec_version will be the first release.)"
  exit 0
fi
last_version=${last_tag#api-v}

if git diff --quiet "$last_tag" -- "$spec"; then
  echo "Contract unchanged since $last_tag. OK."
  exit 0
fi

# Highest of the two versions, by semver order.
highest=$(printf '%s\n%s\n' "$last_version" "$spec_version" | sort -V | tail -1)
if [[ "$spec_version" == "$last_version" || "$highest" != "$spec_version" ]]; then
  echo "Contract changed since $last_tag but version is $spec_version. Raise it above $last_version."
  exit 1
fi

old_spec=$(mktemp)
trap 'rm -f "$old_spec"' EXIT
git show "$last_tag:$spec" > "$old_spec"

if ! go tool oasdiff breaking "$old_spec" "$spec" --fail-on ERR; then
  if [[ "${spec_version%%.*}" -le "${last_version%%.*}" ]]; then
    echo "Breaking change found (see above). Raise the MAJOR version (currently $spec_version, last release $last_version)."
    exit 1
  fi
  echo "Breaking change found, and MAJOR was raised. OK."
fi

echo "Contract $spec_version checked against $last_tag. OK."
