# SPDX-License-Identifier: GPL-2.0-or-later
# Contains source context from postmarketos-initramfs 3.12.9 (GPL-2.0-or-later as declared in APKBUILD).
from pathlib import Path
import hashlib,re,sys
if len(sys.argv)!=2: raise SystemExit("Usage: patch-initramfs-3.12.9.py /path/to/postmarketos-initramfs")
base=Path(sys.argv[1]).resolve()
f=base/"init_functions.sh"
original=f.read_text()
s=original
apk=base/"APKBUILD"
original_apk=apk.read_text()
if "pkgver=3.12.9" not in original_apk:
    raise SystemExit("Expected initramfs 3.12.9")
a='\tlocal losetup_args="--show -Pf --direct-io=on"'
b='\tlocal losetup_args="--show -Pf"\n\tlocal loop_sector_size="${deviceinfo_rootfs_image_sector_size:-512}"'
if s.count(a)!=1:
    digest=hashlib.sha512(f.read_bytes()).hexdigest()
    if "pkgrel=1" in original_apk and b in s and digest+"  init_functions.sh" in original_apk:
        print("Already patched and checksum matches"); raise SystemExit(0)
    raise SystemExit("Unexpected source or partial patch; no changes written")
s=s.replace(a,b,1)
a='''\t\t\t\t# shellcheck disable=SC2086
\t\t\t\tSUBPARTITION_LOOP="$(losetup $losetup_args "$partition")"'''
b='''\t\t\t\t# Use buffered I/O on old kernels with mismatched sector sizes.
\t\t\t\tlocal direct_io="--direct-io=on"
\t\t\t\tlocal part_sector_size
\t\t\t\tpart_sector_size="$(blockdev --getss "$partition" 2>/dev/null)"
\t\t\t\tif [ "$part_sector_size" != "$loop_sector_size" ]; then
\t\t\t\t\techo "$partition has ${part_sector_size:-unknown}-byte sectors,"
\t\t\t\t\techo "loop has $loop_sector_size: not using direct I/O"
\t\t\t\t\tdirect_io=""
\t\t\t\tfi
\t\t\t\t# shellcheck disable=SC2086
\t\t\t\tSUBPARTITION_LOOP="$(losetup $losetup_args $direct_io "$partition")"'''
if s.count(a)!=1: raise SystemExit("Unexpected loop source; no changes written")
s=s.replace(a,b,1)
patched=s.encode()
s=original_apk
if "pkgrel=0" not in s: raise SystemExit("Expected unpatched pkgrel=0")
s=s.replace('pkgrel=0','pkgrel=1',1)
digest=hashlib.sha512(patched).hexdigest()
s,n=re.subn(r'(?m)^[a-f0-9]{128}  init_functions\.sh$',digest+'  init_functions.sh',s)
if n!=1: raise SystemExit("Unexpected checksum entry; no changes written")
f.write_bytes(patched)
apk.write_bytes(s.encode())
print("Patched current initramfs v3.12.9-r1; SHA512",digest)
