#!/bin/sh
# Configure the A51's downstream Linux 4.14 container stack.
# Install signed packages first: docker docker-cli-compose crun iptables iptables-legacy
set -eu
[ "$(id -u)" = 0 ] || { echo "Run as root"; exit 1; }
command -v docker >/dev/null
command -v crun >/dev/null
test -x /usr/sbin/iptables-legacy
test -x /usr/sbin/ip6tables-legacy
mkdir -p /usr/local/sbin /etc/docker
for t in iptables ip6tables; do
    for suffix in "" -save -restore; do
        target="/usr/sbin/$t-legacy$suffix"
        dest="/usr/local/sbin/$t$suffix"
        test -x "$target"
        if [ -e "$dest" ] && [ ! -L "$dest" ]; then
            echo "Refusing to replace existing file: $dest"; exit 1
        fi
        ln -sf "$target" "$dest"
    done
done
line='export PATH="/usr/local/sbin:$PATH"'
grep -qxF "$line" /etc/conf.d/docker || printf '%s\n' "$line" >> /etc/conf.d/docker
# Preserve an existing administrator configuration instead of replacing it.
if [ ! -e /etc/docker/daemon.json ]; then
    cat > /etc/docker/daemon.json <<'JSON'
{
  "runtimes": {
    "crun": {"path": "/usr/bin/crun"}
  },
  "default-runtime": "crun",
  "log-driver": "json-file",
  "log-opts": {"max-size": "5m", "max-file": "3"},
  "ip6tables": true
}
JSON
fi
# Old downstream kernel lacks the modern cgroup2 device BPF hook.
# OpenRC hybrid mode leaves cgroup v1 controllers available.
if [ ! -f /etc/rc.conf.a51-before-container ]; then
    cp -p /etc/rc.conf /etc/rc.conf.a51-before-container
fi
if grep -q '^rc_cgroup_mode=' /etc/rc.conf; then
    sed -i 's/^rc_cgroup_mode=.*/rc_cgroup_mode="hybrid"/' /etc/rc.conf
else
    printf '\n%s\n' 'rc_cgroup_mode="hybrid"' >> /etc/rc.conf
fi
# Android schedtune allows only a small number of groups; don't mount it as a v1 controller.
if grep -q '^rc_cgroup_controllers=' /etc/rc.conf; then
    sed -i 's/^rc_cgroup_controllers=.*/rc_cgroup_controllers="schedtune"/' /etc/rc.conf
else
    printf '%s\n' 'rc_cgroup_controllers="schedtune"' >> /etc/rc.conf
fi
if grep -q '^rc_cgroup_memory_use_hierarchy=' /etc/rc.conf; then
    sed -i 's/^rc_cgroup_memory_use_hierarchy=.*/rc_cgroup_memory_use_hierarchy="YES"/' /etc/rc.conf
else
    printf '%s\n' 'rc_cgroup_memory_use_hierarchy="YES"' >> /etc/rc.conf
fi
# Do not add any user to docker group: it effectively grants root.
# Do not autostart docker until the owner deploys a real workload.
echo "Container base ready. Reboot to enable hybrid cgroups, then test docker as root."
