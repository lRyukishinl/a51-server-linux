#!/bin/sh
# Dedicated Linux lab server host firewall (IPv4 + IPv6 legacy xtables).
# Only changes its own INPUT chains, never flushes Docker's rules.
set -eu
IP4=/usr/sbin/iptables-legacy
IP6=/usr/sbin/ip6tables-legacy
CHAIN=A51_HOST_IN
remove_one() {
    t="$1"
    while "$t" -w -C INPUT -j "$CHAIN" 2>/dev/null; do
        "$t" -w -D INPUT -j "$CHAIN"
    done
    if "$t" -w -nL "$CHAIN" >/dev/null 2>&1; then
        "$t" -w -F "$CHAIN"
        "$t" -w -X "$CHAIN"
    fi
}
if [ "${1:-}" = stop ]; then
    remove_one "$IP4"
    remove_one "$IP6"
    exit 0
fi
# Build both complete chains before attaching either one.
# On an error, detach our chains to avoid locking out the owner.
trap 'remove_one "$IP4" || :; remove_one "$IP6" || :' EXIT
for t in "$IP4" "$IP6"; do
    remove_one "$t"
    "$t" -w -N "$CHAIN"
    "$t" -w -A "$CHAIN" -i lo -j ACCEPT
    "$t" -w -A "$CHAIN" -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
done
"$IP4" -w -A "$CHAIN" -p icmp -j ACCEPT
# DHCP client on LAN, DHCP requests to the USB link's local DHCP server.
"$IP4" -w -A "$CHAIN" -p udp --sport 67 --dport 68 -j ACCEPT
"$IP4" -w -A "$CHAIN" -i usb0 -p udp --sport 68 --dport 67 -j ACCEPT
# Private network only; public source addresses may not use SSH.
for dev in wlan0 usb0 eth0; do
    for cidr in 10.0.0.0/8 172.16.0.0/12 192.168.0.0/16; do
        "$IP4" -w -A "$CHAIN" -i "$dev" -s "$cidr" -p tcp --dport 22 -j ACCEPT
    done
done
"$IP4" -w -A "$CHAIN" -j DROP
# Neighbor discovery / IPv6 diagnostics must not be blocked.
"$IP6" -w -A "$CHAIN" -p ipv6-icmp -j ACCEPT
"$IP6" -w -A "$CHAIN" -p udp --sport 547 --dport 546 -j ACCEPT
"$IP6" -w -A "$CHAIN" -j DROP
"$IP4" -w -I INPUT 1 -j "$CHAIN"
"$IP6" -w -I INPUT 1 -j "$CHAIN"
trap - EXIT
