# SPDX-License-Identifier: GPL-3.0-or-later
# Contains source context from pmbootstrap/pmb/core/apk_package.py (pmbootstrap 3.12.1).
from pathlib import Path
import sys
if len(sys.argv)!=2: raise SystemExit("Usage: patch-apk-index.py /path/to/pmbootstrap")
root=Path(sys.argv[1]).resolve()
p=root/"pmb/core/apk_package.py"
old='''            if key in ret:
                raise RuntimeError(f"Key {key} specified twice in block: {ret}")'''
new='''            if key in ret:
                # Alpine edge indexes may split very long provides lists across lines.
                # Preserve every capability, but reject duplicate scalar/required keys.
                if key == "provides":
                    ret[key] = (ret[key] + " " + line[2:]).strip()
                    continue
                raise RuntimeError(f"Key {key} specified twice in block: {ret}")'''
s=p.read_text()
if old in s and new not in s:
    p.write_text(s.replace(old,new,1))
elif new not in s:
    raise SystemExit("Parser source changed unexpectedly")
sys.path.insert(0,str(root))
from pmb.core.apk_package import ApkPackage
pkg=ApkPackage.from_apkindex_block(["P:demo","V:1-r0","A:aarch64","p:cap1=1 cap2=1","p:cap3=1"])
assert pkg.provides==["cap1","cap2","cap3"],pkg.provides
try: ApkPackage.from_apkindex_block(["P:demo","P:bad","V:1-r0","A:aarch64"])
except RuntimeError: pass
else: raise AssertionError("Duplicate scalar accepted")
print("APK parser compatibility tests passed")
