#!/bin/bash
# Usage: backup-sqlite.sh SOURCE_DB BACKUP_DIRECTORY
if [[ $# -ne 2 ]]; then
  printf 'Usage: backup-sqlite.sh SOURCE_DB BACKUP_DIRECTORY\n' >&2
  exit 1
fi
if [[ ! -f "$1" ]]; then
  printf 'Source database is not a file: %s\n' "$1" >&2
  exit 1
fi
if [[ ! -d "$2" ]]; then
  printf 'Backup directory does not exist: %s\n' "$2" >&2
  exit 1
fi
umask 077

cleanup() {
  if [[ -d "$tempdir" ]] && ! rm -r -- "$tempdir"; then
    printf 'Could not remove temporary backup directory: %s\n' "$tempdir" >&2
  fi
}

if ! tempdir=$(mktemp -d -- "$2/.backup.XXXXXX"); then
  printf 'Could not create backup directory\n' >&2
  exit 1
fi
trap cleanup EXIT
backup_file="$tempdir/data.db"
# Escape only the argument inside the SQLite dot command.
backup_arg=${backup_file//\\/\\\\}
backup_arg=${backup_arg//\"/\\\"}
if ! sqlite3 -readonly -bail "$1" ".backup \"$backup_arg\""; then
  printf 'Backup data.db to %s failed\n' "$tempdir" >&2
  exit 1
fi

if ! check_result=$(sqlite3 -readonly -bail "$backup_file" 'PRAGMA integrity_check; PRAGMA foreign_key_check;') ||
  [[ "$check_result" != ok ]]; then
  printf 'Backup verification failed: %s\n' "$backup_file" >&2
  if [[ -n "$check_result" ]]; then
    printf '%s\n' "$check_result" >&2
  fi
  exit 1
fi

if ! stamp=$(date -u +%Y-%m-%d-%H-%M-%SZ); then
  printf 'Could not determine backup timestamp\n' >&2
  exit 1
fi
backup_dir="$2/$stamp.${tempdir##*.}"

# Some versions of mv -n report success when they skip a collision.
if ! mv -nT -- "$tempdir" "$backup_dir" || [[ -e "$tempdir" ]]; then
  printf 'Could not archive backup in: %s\n' "$backup_dir" >&2
  exit 1
fi

printf 'Backup created: %s/data.db\n' "$backup_dir"
