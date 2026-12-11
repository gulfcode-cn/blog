#!/bin/bash
set -euo pipefail
umask 077

# 用法：sudo gulfcode-install-release ~/Downloads/gulfcode-release.0.3.1.xxxxxx/gulfcode-0.3.1-linux-amd64.tar.gz
# 本地演练可覆盖根目录并跳过服务重启：
#   GULFCODE_ROOT=/tmp/gulfcode-test GULFCODE_SKIP_RESTART=1 bash deploy/install-release.sh <发布压缩包>

if (( $# != 1 )); then
  printf 'Usage: %s RELEASE_ARCHIVE\n' "${0##*/}" >&2
  exit 1
fi

install_root=${GULFCODE_ROOT:-/opt/gulfcode}
service_name=${GULFCODE_SERVICE:-gulfcode.service}
service_user=${GULFCODE_SERVICE_USER:-gulfcode}
health_url=${GULFCODE_HEALTH_URL:-http://127.0.0.1:8080/api/course-editions}
skip_restart=${GULFCODE_SKIP_RESTART:-0}

if [[ $install_root == /opt/gulfcode && $EUID -ne 0 ]]; then
  printf 'Run this script as root (e.g. with sudo).\n' >&2
  exit 1
fi

if [[ ! -f $1 ]]; then
  printf 'Release archive does not exist or is not a file: %s\n' "$1" >&2
  exit 1
fi
archive_dir=$(cd -- "$(dirname -- "$1")" && pwd -P)
bundle_name=$(basename -- "$1")
bundle_path="${archive_dir%/}/$bundle_name"

# 统一跟踪本次创建的临时目录与临时链接，退出时无论成功或失败都负责清理。
unpack_dir=""
staged_backend=""
staged_frontend=""
staged_release=""
staged_current=""

cleanup() {
  local path
  for path in "$staged_current" "$staged_release" "$staged_frontend" "$staged_backend" "$unpack_dir"; do
    if [[ -n $path && ( -e $path || -L $path ) ]]; then
      if ! rm -rf -- "$path"; then
        printf 'Could not remove temporary path: %s\n' "$path" >&2
      fi
    fi
  done
}
trap cleanup EXIT

# 1. 解析压缩包文件名中的版本号，并验证同目录的 SHA-256 校验和。
shopt -s nullglob
if [[ ! $bundle_name =~ ^gulfcode-([0-9]+\.[0-9]+\.[0-9]+)-linux-amd64\.tar\.gz$ ]]; then
  printf 'Release archive name must match gulfcode-MAJOR.MINOR.PATCH-linux-amd64.tar.gz: %s\n' "$bundle_name" >&2
  exit 1
fi
version=${BASH_REMATCH[1]}

checksum_path="${bundle_path}.sha256"
if [[ ! -f $checksum_path ]]; then
  printf 'Checksum file is missing: %s\n' "$checksum_path" >&2
  exit 1
fi

checksum_line=$(<"$checksum_path")
checksum_hash=${checksum_line%%  *}
checksum_file=${checksum_line#*  }
if [[ $checksum_line == *$'\n'* || ! $checksum_hash =~ ^[0-9a-f]{64}$ || $checksum_file != "$bundle_name" ]]; then
  printf 'Checksum file must contain a single SHA-256 entry for %s.\n' "$bundle_name" >&2
  exit 1
fi

# 用子 shell 包住 cd，避免改变主脚本的工作目录；set -e 仍会捕获校验失败。
(
  cd -- "$archive_dir"
  sha256sum -c -- "$bundle_name.sha256"
)

# 2. 目标版本已存在时拒绝覆盖，保护历史发布与回滚点。
version_dir="$install_root/releases/$version"
if [[ -e $version_dir || -L $version_dir ]]; then
  printf 'Release %s already exists: %s\n' "$version" "$version_dir" >&2
  exit 1
fi

# 3. 解压前先检查归档条目路径安全，再解压到临时目录并核对包内结构。
archive_entries=$(tar -tzf "$bundle_path")
if [[ -z $archive_entries ]]; then
  printf 'Release archive is empty: %s\n' "$bundle_path" >&2
  exit 1
fi
while IFS= read -r entry; do
  if [[ -z $entry || $entry == /* || $entry == .. || $entry == ../* || $entry == */.. || $entry == */../* ]]; then
    printf 'Unsafe archive entry: %s\n' "$entry" >&2
    exit 1
  fi
  if [[ $entry != backend/* && $entry != frontend/* ]]; then
    printf 'Unexpected archive entry outside backend/ or frontend/: %s\n' "$entry" >&2
    exit 1
  fi
done <<< "$archive_entries"

unpack_dir=$(mktemp -d -- "/tmp/gulfcode-install.${version}.XXXXXX")
tar --no-same-owner -xzf "$bundle_path" -C "$unpack_dir"

if [[ -n $(find "$unpack_dir" -type l) ]]; then
  printf 'Release archive must not contain symbolic links.\n' >&2
  exit 1
fi

backend_dirs=("$unpack_dir"/backend/*)
backend_matches=("$unpack_dir"/backend/*/gulfcode)
if (( ${#backend_dirs[@]} != 1 || ${#backend_matches[@]} != 1 )) || [[ ! -f ${backend_matches[0]} ]]; then
  printf 'Archive must contain exactly one backend/<build_id>/gulfcode binary.\n' >&2
  exit 1
fi
extracted_backend=${backend_matches[0]}
backend_parent=${extracted_backend%/gulfcode}
backend_build_id=${backend_parent##*/}
if [[ ! $backend_build_id =~ ^[0-9a-f]{7,40}$ ]]; then
  printf 'Invalid backend build ID in archive: %s\n' "$backend_build_id" >&2
  exit 1
fi

frontend_dirs=("$unpack_dir"/frontend/*)
frontend_matches=("$unpack_dir"/frontend/*/dist)
if (( ${#frontend_dirs[@]} != 1 || ${#frontend_matches[@]} != 1 )) || [[ ! -d ${frontend_matches[0]} ]]; then
  printf 'Archive must contain exactly one frontend/<build_id>-api/dist directory.\n' >&2
  exit 1
fi
extracted_dist=${frontend_matches[0]}
frontend_parent=${extracted_dist%/dist}
frontend_build_id=${frontend_parent##*/}
if [[ ! $frontend_build_id =~ ^[0-9a-f]{7,40}-api$ ]]; then
  printf 'Invalid frontend build ID in archive: %s\n' "$frontend_build_id" >&2
  exit 1
fi
if [[ ! -s "$extracted_dist/index.html" || ! -s "$extracted_dist/release-id.txt" ]]; then
  printf 'Frontend dist is missing index.html or release-id.txt.\n' >&2
  exit 1
fi
release_id=$(<"$extracted_dist/release-id.txt")
if [[ $release_id != "$frontend_build_id" ]]; then
  printf 'Frontend release-id.txt (%s) does not match directory (%s).\n' "$release_id" "$frontend_build_id" >&2
  exit 1
fi

# 4. 逐级确保安装树基础目录存在且权限为 0755。
for dir in \
  "$install_root" \
  "$install_root/builds" \
  "$install_root/builds/backend" \
  "$install_root/builds/frontend" \
  "$install_root/releases"; do
  if [[ ! -d $dir ]]; then
    if (( EUID == 0 )); then
      install -d -o root -g root -m 0755 -- "$dir"
    else
      install -d -m 0755 -- "$dir"
    fi
  fi
done

# 5. 安装或复用后端构建（先写入同级临时目录，设好权限后再原子改名发布）。
backend_build_dir="$install_root/builds/backend/$backend_build_id"
if [[ -e $backend_build_dir || -L $backend_build_dir ]]; then
  if [[ ! -d $backend_build_dir || -L $backend_build_dir || ! -f "$backend_build_dir/gulfcode" || ! -x "$backend_build_dir/gulfcode" ]]; then
    printf 'Existing backend build is incomplete: %s\n' "$backend_build_dir" >&2
    exit 1
  fi
  backend_status="reused"
else
  staged_backend=$(mktemp -d -- "$install_root/builds/backend/.${backend_build_id}.XXXXXX")
  install -m 0755 -- "$extracted_backend" "$staged_backend/gulfcode"
  chmod 0755 -- "$staged_backend"
  if (( EUID == 0 )); then
    chown -R root:root -- "$staged_backend"
  fi
  if ! mv -nT -- "$staged_backend" "$backend_build_dir" || [[ -e $staged_backend ]]; then
    printf 'Could not publish backend build: %s\n' "$backend_build_dir" >&2
    exit 1
  fi
  staged_backend=""
  backend_status="installed"
fi

# 6. 安装或复用前端构建。
frontend_build_dir="$install_root/builds/frontend/$frontend_build_id"
if [[ -e $frontend_build_dir || -L $frontend_build_dir ]]; then
  if [[ ! -d "$frontend_build_dir/dist" || -L $frontend_build_dir || ! -s "$frontend_build_dir/dist/index.html" || ! -s "$frontend_build_dir/dist/release-id.txt" ]]; then
    printf 'Existing frontend build is incomplete: %s\n' "$frontend_build_dir" >&2
    exit 1
  fi
  frontend_status="reused"
else
  staged_frontend=$(mktemp -d -- "$install_root/builds/frontend/.${frontend_build_id}.XXXXXX")
  cp -R -- "$extracted_dist" "$staged_frontend/dist"
  find "$staged_frontend" -type d -exec chmod 0755 -- {} +
  find "$staged_frontend" -type f -exec chmod 0644 -- {} +
  if (( EUID == 0 )); then
    chown -R root:root -- "$staged_frontend"
  fi
  if ! mv -nT -- "$staged_frontend" "$frontend_build_dir" || [[ -e $staged_frontend ]]; then
    printf 'Could not publish frontend build: %s\n' "$frontend_build_dir" >&2
    exit 1
  fi
  staged_frontend=""
  frontend_status="installed"
fi

# 7. 在同级临时目录组装 releases/<version> 的相对软链接，并在切换前做自检。
staged_release=$(mktemp -d -- "$install_root/releases/.${version}.XXXXXX")
chmod 0755 -- "$staged_release"
ln -sT -- "../../builds/backend/$backend_build_id/gulfcode" "$staged_release/gulfcode"
ln -sT -- "../../builds/frontend/$frontend_build_id/dist" "$staged_release/dist"
if (( EUID == 0 )); then
  chown -h root:root -- "$staged_release" "$staged_release/gulfcode" "$staged_release/dist"
fi

if ! resolved_backend=$(readlink -e -- "$staged_release/gulfcode") || [[ ! -f $resolved_backend || ! -x $resolved_backend ]]; then
  printf 'Staged backend link is not executable: %s\n' "$staged_release/gulfcode" >&2
  exit 1
fi
if ! resolved_dist=$(readlink -e -- "$staged_release/dist") || [[ ! -d $resolved_dist || ! -s "$resolved_dist/index.html" || ! -s "$resolved_dist/release-id.txt" ]]; then
  printf 'Staged frontend link is incomplete: %s\n' "$staged_release/dist" >&2
  exit 1
fi
if (( EUID == 0 )); then
  # 先切到 /，避免在 0700 的普通用户家目录内调用 runuser 时受当前工作目录权限影响。
  if ! (cd / && runuser -u "$service_user" -- test -x "$staged_release/gulfcode"); then
    printf 'Service user %s cannot execute %s\n' "$service_user" "$staged_release/gulfcode" >&2
    exit 1
  fi
  if ! (cd / && runuser -u "$service_user" -- test -r "$staged_release/dist/index.html"); then
    printf 'Non-root user %s cannot read %s\n' "$service_user" "$staged_release/dist/index.html" >&2
    exit 1
  fi
fi

if ! mv -nT -- "$staged_release" "$version_dir" || [[ -e $staged_release ]]; then
  printf 'Could not publish release directory: %s\n' "$version_dir" >&2
  exit 1
fi
staged_release=""

# 8. 记录切换前的 current 目标，并用临时软链接原子替换 current。
prev_target=""
if [[ -L "$install_root/current" ]]; then
  prev_target=$(readlink -- "$install_root/current")
elif [[ -e "$install_root/current" ]]; then
  printf 'Refusing to replace non-symlink: %s/current\n' "$install_root" >&2
  exit 1
fi

staged_current=$(mktemp -- "$install_root/.current.next.XXXXXX")
ln -sfnT -- "releases/$version" "$staged_current"
if (( EUID == 0 )); then
  chown -h root:root -- "$staged_current"
fi
mv -Tf -- "$staged_current" "$install_root/current"
staged_current=""

# 9. 重启 Go 服务并核对进程与 HTTP 接口就绪（Caddy 按请求读取 current/dist，无需重启）。
# gulfcode.service 为 Type=exec，restart 在 execve 后即返回，需轮询回环接口确认数据库与监听初始化成功。
if [[ $skip_restart == 1 ]]; then
  service_status="skipped"
else
  if ! systemctl restart "$service_name" || ! systemctl is-active --quiet "$service_name"; then
    printf 'Service %s failed to become active after switching current to releases/%s.\n' "$service_name" "$version" >&2
    if [[ -n $prev_target ]]; then
      printf 'Previous current target was: %s\n' "$prev_target" >&2
    fi
    printf 'Inspect logs with: journalctl -u %s -n 30 --no-pager\n' "$service_name" >&2
    exit 1
  fi

  if [[ -n $health_url ]]; then
    probe_ok=0
    for (( attempt = 1; attempt <= 15; attempt++ )); do
      if ! systemctl is-active --quiet "$service_name"; then
        break
      fi
      if curl -fsS --max-time 2 -o /dev/null "$health_url" 2>/dev/null; then
        probe_ok=1
        break
      fi
      sleep 0.2
    done
    if (( ! probe_ok )); then
      printf 'Health check failed at %s after restarting %s for release %s.\n' "$health_url" "$service_name" "$version" >&2
      if [[ -n $prev_target ]]; then
        printf 'Previous current target was: %s\n' "$prev_target" >&2
      fi
      printf 'Inspect logs with: journalctl -u %s -n 30 --no-pager\n' "$service_name" >&2
      exit 1
    fi
  fi
  service_status="active"
fi

printf 'Installed release %s\n' "$version"
printf '  backend:  %s (%s)\n' "$backend_build_id" "$backend_status"
printf '  frontend: %s (%s)\n' "$frontend_build_id" "$frontend_status"
printf '  current:  %s -> releases/%s\n' "${prev_target:-<none>}" "$version"
printf '  service:  %s (%s)\n' "$service_name" "$service_status"
