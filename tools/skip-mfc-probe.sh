#!/bin/sh
# Avoid desktop video capability probes that block dedicated Galaxy A51 boot.
# This does not disable the MFC kernel driver or other video devices.
set -eu
[ "$(id -u)" = 0 ] || { echo "Run as root"; exit 1; }
vendor=/usr/lib/udev/rules.d/60-persistent-v4l.rules
override=/etc/udev/rules.d/60-persistent-v4l.rules
test -r "$vendor"
test -d /sys/devices/platform/12c30000.mfc0/video4linux
mkdir -p /etc/udev/rules.d
if [ -e "$override" ] && ! grep -q '^# A51 SERVER: bypass MFC' "$override"; then
    echo "Refusing to overwrite existing local rule: $override"
    exit 1
fi
matches="$(grep -c '^IMPORT{program}="v4l_id' "$vendor")"
[ "$matches" -eq 1 ]
{
    echo '# A51 SERVER: bypass MFC capability probe in headless server mode.'
    awk '/^IMPORT\{program\}="v4l_id/ { print "KERNELS==\"12c30000.mfc0\", GOTO=\"persistent_v4l_end\"" } { print }' "$vendor"
} > "$override.new"
grep -q 'KERNELS=="12c30000.mfc0"' "$override.new"
mv "$override.new" "$override"
udevadm control --reload-rules
# Do not trigger devices again; apply during the next normal reboot.
echo "Targeted A51 MFC rule installed."
