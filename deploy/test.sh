#!/bin/sh
# Installs, backs up, restores and updates a throwaway server, apart from any real one on this machine.
# Needs localhost/pauta:test and localhost/pauta-reverb:test, built from this folder.
set -eu

# Two servers at once, as the parts don't depend on each other.
case ${1:-} in
    '')
        "$0" data & data=$!
        "$0" update & update=$!
        trap 'kill $data $update 2>/dev/null; wait' INT TERM
        status=0
        wait $data || status=1
        wait $update || status=1
        exit $status
        ;;
    data) export HTTP_PORT=8089 HTTPS_PORT=8449 ;;
    update) export HTTP_PORT=8090 HTTPS_PORT=8450 ;;
    *) echo "usage: $0 [data|update]"; exit 1 ;;
esac
part=$1
export COMPOSE_PROJECT_NAME="pauta-selftest-$part" PAUTA_IMAGE="localhost/pauta-selftest-$part"
dir=$(mktemp -d)
cd "$dir"

clean() {
    status=$?
    [ "$status" -eq 0 ] || { echo "FAILED ($part), last output:"; tail -n 30 out 2>/dev/null; }
    for where in "$dir" "$dir/other"; do [ ! -f "$where/compose.yml" ] || (cd "$where" && docker compose down -v >/dev/null 2>&1) || true; done
    for tag in latest one two broken; do docker rmi -f "$PAUTA_IMAGE:$tag" "$PAUTA_IMAGE-reverb:$tag" >/dev/null 2>&1 || true; done
    rm -rf "$dir"
    exit "$status"
}
trap clean EXIT
trap 'exit 1' INT TERM

pass() { echo "ok   $*"; }
fails() { if "$@" > out 2>&1; then echo "should have failed: $*"; exit 1; fi; }
release() {
    printf 'FROM localhost/pauta:test\nUSER 0\nRUN echo %s > deploy/VERSION%s\nUSER pauta\n' "$1" "${2:-}" | docker build -q -t "$PAUTA_IMAGE:$1" - >/dev/null
    docker tag localhost/pauta-reverb:test "$PAUTA_IMAGE-reverb:$1"
    docker tag "$PAUTA_IMAGE:$1" "$PAUTA_IMAGE:latest"
}
sql() { docker compose exec -T postgres psql -qAtU pauta pauta -c "$1" 2>/dev/null; }
bucket() {
    docker run --rm -i --network "${COMPOSE_PROJECT_NAME}_default" -e "MC_HOST_local=http://pauta:$(sed -n s/^MINIO_PASSWORD=//p .env)@minio:9000" \
        cgr.dev/chainguard/minio-client:latest "$@" 2>/dev/null
}
name() { sql 'select name from settings'; }
# MinIO takes a moment to answer after a start.
file() { bucket ready local >/dev/null; bucket cat local/pauta/marker.txt; }
is() { [ "$1" = "$2" ] || { echo "want '$2', got '$1'"; exit 1; }; }

release one
docker run --rm "$PAUTA_IMAGE:one" cat deploy/pauta > pauta
chmod +x pauta

if [ "$part" = data ]; then
printf 'https://x.com\n' > in; fails ./pauta install < in
printf 'pauta.localhost\nn\n' > in; fails ./pauta install < in
[ ! -f .env ]
pass "a wrong domain or a refused DNS warning installs nothing"
fi

printf 'pauta.localhost\ns\n' > in; ./pauta install < in > out 2>&1
grep -q "https://pauta.localhost/setup?token=$(sed -n s/^SETUP_TOKEN=//p .env)" out
is "$(stat -c %a .env)" 600
if [ "$part" = data ]; then
cp .env first.env
./pauta install > out 2>&1 < /dev/null
cmp .env first.env
pass "install shows the setup link, and again keeps the passwords"
fi

sql "update settings set name = 'antes'"
echo antes | bucket pipe local/pauta/marker.txt >/dev/null
is "$(file)" antes

if [ "$part" = data ]; then
./pauta backup > out 2>&1
backup=$(ls backups/*.tar)
is "$(stat -c %a "$backup")" 600
is "$(file)" antes
pass "backup leaves the files served"

sql "update settings set name = 'depois'"
echo depois | bucket pipe local/pauta/marker.txt >/dev/null
echo extra | bucket pipe local/pauta/extra.txt >/dev/null
head -c 20000 "$backup" > cut.tar
fails ./pauta restore cut.tar < /dev/null
echo sim > in; fails ./pauta restore "$backup" < in
is "$(name)" depois
pass "a cut backup or an unconfirmed restore changes nothing"

echo restaurar > in; ./pauta restore "$backup" < in > out 2>&1
is "$(name)" antes
is "$(file)" antes
is "$(bucket cat local/pauta/extra.txt || true)" ""
pass "restore brings back the database and the files"
exit
fi

release two
./pauta update > out 2>&1
is "$(sed -n s/^PAUTA_VERSION=//p .env)" two
is "$(name)" antes
./pauta update 2>&1 | grep -q "já está na versão two"
pass "update backs up and changes the version"

release broken ' && echo exit 1 > app'
fails ./pauta update
grep -q "Para voltar à two" out
undo=$(sed -n 's/.*\.\/pauta restore //p' out)
[ -f "$undo" ]
echo restaurar > in; ./pauta restore "$undo" < in > out 2>&1
is "$(sed -n s/^PAUTA_VERSION=//p .env)" two
is "$(name)" antes
pass "a broken update says how to go back, and going back works"

docker compose down -v >/dev/null 2>&1
mkdir other; cp pauta other/; cp "$undo" other/copy.tar
(./other/pauta restore other/copy.tar < in) > out 2>&1
cd other
is "$(name)" antes
is "$(file)" antes
pass "another server starts from the script and a backup alone"
