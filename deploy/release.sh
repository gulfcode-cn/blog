#!/bin/bash
set -euo pipefail
umask 077

local_only=0
if [[ ${1:-} == --local ]]; then
  local_only=1
  shift
fi

if (( $# != 1 && $# != 3 )); then
  printf 'Usage: bash deploy/release.sh [--local] VERSION [BACKEND_GIT_HASH FRONTEND_GIT_HASH]\n' >&2
  exit 1
fi

version=$1
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'Release version must use the MAJOR.MINOR.PATCH format.\n' >&2
  exit 1
fi

repo_root=$(git -C "$(dirname -- "${BASH_SOURCE[0]}")" rev-parse --show-toplevel)
revision=$(git -C "$repo_root" rev-parse --verify HEAD)
build_id=$(git -C "$repo_root" rev-parse --short=7 "$revision")

if (( $# == 3 )); then
  for expected_hash in "$2" "$3"; do
    if ! expected_revision=$(git -C "$repo_root" rev-parse --verify --quiet --end-of-options "${expected_hash}^{commit}") ||
      [[ $expected_revision != "$revision" ]]; then
      printf 'Both supplied Git hashes must match the current commit (%s).\n' "$build_id" >&2
      exit 1
    fi
  done
fi

check_build_sources() {
  local current_revision changes
  current_revision=$(git -C "$repo_root" rev-parse --verify HEAD)
  changes=$(git -C "$repo_root" status --porcelain --untracked-files=all -- backend frontend)
  if [[ $current_revision != "$revision" || -n $changes ]]; then
    printf 'Build sources must match the selected commit (%s).\n' "$build_id" >&2
    if [[ -n $changes ]]; then
      printf '%s\n' "$changes" >&2
    fi
    exit 1
  fi
}

check_build_sources

package_dir=$(mktemp -d "/tmp/gulfcode-release.${version}.XXXXXX")
staging_dir="$package_dir/staging"
backend_file="backend/$build_id/gulfcode"
frontend_id="$build_id-api"
frontend_dist="frontend/$frontend_id/dist"
bundle="gulfcode-$version-linux-amd64.tar.gz"
upload_dir="Downloads/${package_dir##*/}"

printf 'Building release %s from %s in %s\n' "$version" "$revision" "$package_dir"
mkdir -p -- "$staging_dir/backend/$build_id" "$staging_dir/frontend/$frontend_id"

(
  umask 022
  cd "$repo_root/backend"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$staging_dir/$backend_file" .
)
(
  umask 022
  cd "$repo_root/frontend"
  VITE_DATA_SOURCE=api npm run build -- --outDir "$staging_dir/$frontend_dist"
)

if [[ ! -x "$staging_dir/$backend_file" || ! -s "$staging_dir/$frontend_dist/index.html" ]]; then
  printf 'Build output is missing or incomplete. Inspect %s.\n' "$staging_dir" >&2
  exit 1
fi
check_build_sources
printf '%s\n' "$frontend_id" > "$staging_dir/$frontend_dist/release-id.txt"
chmod 0644 -- "$staging_dir/$frontend_dist/release-id.txt"

(
  cd "$package_dir"
  tar -czf "$bundle" -C "$staging_dir" "$backend_file" "$frontend_dist"
  sha256sum "$bundle" > "$bundle.sha256"
  sha256sum -c "$bundle.sha256"
)

if (( local_only )); then
  printf 'Local package: %s/%s\n' "$package_dir" "$bundle"
  exit 0
fi

printf 'Uploading to server:%s/\n' "$upload_dir"
ssh -o ClearAllForwardings=yes server "umask 077 && cd -- \"\$HOME\" && mkdir -p -- Downloads && mkdir -- '$upload_dir'"
scp -- "$package_dir/$bundle" "$package_dir/$bundle.sha256" "server:$upload_dir/"
ssh -o ClearAllForwardings=yes server "cd -- \"\$HOME/$upload_dir\" && sha256sum -c -- '$bundle.sha256'"
printf 'Upload verified at server:~/%s/\nLocal package: %s/%s\n' "$upload_dir" "$package_dir" "$bundle"
