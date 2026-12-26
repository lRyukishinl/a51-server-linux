#!/bin/sh
# Isolated smoke test for a future PostgreSQL workload. No real user data.
set -eu
[ "$(id -u)" = 0 ] || exit 1
name=a51-pg-lab-smoke
started=0
created=""
containerd_started=0
cleanup() {
    if [ -n "$created" ]; then
        docker stop -t 15 "$created" >/dev/null 2>&1 || :
        docker rm -v "$created" >/dev/null 2>&1 || :
    fi
    if [ "$started" = 1 ]; then
        rc-service docker stop >/dev/null || :
        if [ "$containerd_started" = 1 ]; then rc-service containerd stop >/dev/null || :; fi
    fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP
if ! rc-service docker status >/dev/null 2>&1; then
    if ! rc-service containerd status >/dev/null 2>&1; then containerd_started=1; fi
    started=1
    rc-service docker start
fi
for i in $(seq 1 20); do docker info >/dev/null 2>&1 && break; sleep 2; done
docker info --format 'Runtime={{.DefaultRuntime}} Cgroup={{.CgroupVersion}} Storage={{.Driver}}'
# No published ports or interfaces. The trust method is allowed ONLY inside this disposable, isolated test.
if docker inspect "$name" >/dev/null 2>&1; then echo "Test name already exists; refusing to overwrite it"; exit 1; fi
created=$(docker create --name "$name" --network none --memory 512m --cpus 2 --shm-size 64m \
    -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_INITDB_ARGS=--locale=C \
    postgres:16-alpine)
docker start "$created" >/dev/null
ok=0
for i in $(seq 1 45); do
    if docker exec "$created" pg_isready -U postgres >/dev/null 2>&1; then ok=1; break; fi
    sleep 2
done
if [ "$ok" = 0 ]; then docker logs "$created" | tail -n 40; exit 1; fi
docker exec "$created" psql -U postgres -Atc 'SELECT version();'
docker exec "$created" pgbench -U postgres -i -s 1 -q postgres
docker exec "$created" pgbench -U postgres -c 8 -j 2 -T 15 -S postgres
docker stats --no-stream --format '{{.Name}} CPU={{.CPUPerc}} RAM={{.MemUsage}}' "$created"
docker exec "$created" psql -U postgres -Atc 'SELECT count(*) FROM pgbench_accounts; SELECT pg_size_pretty(pg_database_size(current_database()));'
echo PG_SMOKE_TEST_OK
