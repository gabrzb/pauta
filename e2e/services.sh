#!/usr/bin/env bash
# Postgres, RustFS and Mailpit without containers, for the macOS and Windows runners of GitHub Actions.
set -euo pipefail
dir="$(mktemp -d)"
cd "$dir"

get() {
    curl -fsSL --retry 5 -o "$2" "https://github.com/$1/$2"
    if command -v sha256sum >/dev/null; then sum="$(sha256sum "$2")"; else sum="$(shasum -a 256 "$2")"; fi
    [ "${sum%% *}" = "$3" ] || { echo "$2 isn't the file it should be"; exit 1; }
}
rustfs=rustfs/rustfs/releases/download/1.1.0
mailpit=axllent/mailpit/releases/download/v1.35.1

case "$(uname -s)" in
    Darwin)
        get $rustfs rustfs-macos-aarch64-v1.1.0.zip 952482d9a68feab924efd9e42ca6c7eecca3235c53f424a1b97a12c63662efb4
        get $mailpit mailpit-darwin-arm64.tar.gz b4a10f859ceaef30f19aa320571a4ea0c885d127e67dcede2bb4da66dd15443a
        unzip -q rustfs-*.zip
        tar xzf mailpit-*.tar.gz
        brew install --quiet postgresql@17
        bin="$(brew --prefix postgresql@17)/bin"
        "$bin/initdb" -U pauta -D postgres >/dev/null
        "$bin/pg_ctl" -D postgres -l postgres.log -w start
        ;;
    *)
        get $rustfs rustfs-windows-x86_64-v1.1.0.zip 4252b25f06682cd08de9b4a97ed5aed95dad3fa0c8cb0cf46b7f08a7276ac664
        get $mailpit mailpit-windows-amd64.zip 9d2c3cff5066130b4ec441a6d4e8bc53bc291ad9eaaab640ae120f912d708d27
        7z x -y rustfs-*.zip > /dev/null
        7z x -y mailpit-*.zip > /dev/null
        bin="$(cygpath "$PGBIN")"
        powershell -Command "Set-Service postgresql-x64-17 -StartupType Manual; Start-Service postgresql-x64-17"
        PGPASSWORD=root "$bin/psql" -h 127.0.0.1 -U postgres -qc "create role pauta superuser login password 'pauta'"
        ;;
esac
PGPASSWORD=pauta "$bin/createdb" -h 127.0.0.1 -U pauta pauta_e2e

chmod +x rustfs* mailpit*
mkdir data
RUSTFS_ACCESS_KEY=pauta RUSTFS_SECRET_KEY=pauta-secret RUSTFS_CONSOLE_ENABLE=false \
    RUSTFS_CORS_ALLOWED_ORIGINS=http://127.0.0.1:8001 \
    nohup ./rustfs server --address 127.0.0.1:9000 ./data > rustfs.log 2>&1 &
nohup ./mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 > mailpit.log 2>&1 &

export AWS_ACCESS_KEY_ID=pauta AWS_SECRET_ACCESS_KEY=pauta-secret AWS_DEFAULT_REGION=us-east-1
try() {
    for _ in $(seq 30); do
        "$@" && return
        sleep 1
    done
    tail -n 30 ./*.log
    exit 1
}
try aws --endpoint-url http://127.0.0.1:9000 s3 mb s3://pauta
try curl -sf http://127.0.0.1:8025/readyz
