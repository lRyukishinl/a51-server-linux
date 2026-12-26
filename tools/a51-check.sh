#!/bin/sh
# Local read-only checklist; no secrets, writes, package upgrades or externally exposed ports.
set -eu
echo "== Kernel & resources =="
uname -srmo
free -m
df -h /
echo "== Critical services =="
for svc in a51-panel a51-firewall a51-keepawake dropbear networkmanager chronyd; do
    printf '%s: ' "$svc"; rc-service "$svc" status || :
done
echo "== Battery (driver readings) =="
for key in status health capacity temp batt_full_capacity; do
    f="/sys/class/power_supply/battery/$key"
    if [ -r "$f" ]; then printf '%s: ' "$key"; cat "$f"; fi
done
echo "== Legacy firewall =="
if [ "$(id -u)" = 0 ]; then
    for t in /usr/sbin/iptables-legacy /usr/sbin/ip6tables-legacy; do
        if [ -x "$t" ]; then
            "$t" -C INPUT -j A51_HOST_IN && echo "$t: INPUT chain attached" || echo "$t: CHECK RULES"
            "$t" -C A51_HOST_IN -j DROP && echo "$t: DROP rule present" || echo "$t: CHECK DROP"
        fi
    done
else
    echo "Run with sudo for firewall checks"
fi
echo "== Boot pins =="
grep -E '^(linux-samsung-a51|postmarketos-initramfs)=' /etc/apk/world || :
echo "== Time synchronization =="
chronyc tracking | grep -E 'Stratum|System time|Leap status' || :
echo "== Display =="
rc-service msm-fb-refresher status || :
sha256sum /usr/local/bin/a51-panel
