# Third-party notices / Avisos de terceiros

The original HUD, original server utilities and original documentation in this repository are MIT-licensed. The license does not relicense upstream software. Two patch helpers contain upstream source context and retain compatible copyleft licenses:

| File | License | Upstream |
|---|---|---|
| `tools/patch-apk-index.py` | GPL-3.0-or-later | [pmbootstrap](https://gitlab.postmarketos.org/postmarketOS/pmbootstrap), 3.12.1, `pmb/core/apk_package.py` |
| `tools/patch-initramfs-3.12.9.py` | GPL-2.0-or-later | [pmaports](https://gitlab.postmarketos.org/postmarketOS/pmaports), postmarketos-initramfs 3.12.9, `init_functions.sh` / `APKBUILD` |

See the full texts in [LICENSES](LICENSES/). The exact upstream sources and revisions are linked in [the build notes](docs/build-native.md). No proprietary firmware, boot image, TWRP binaries, kernel binaries or operating system image are redistributed here.

The HUD depends on the Go standard library and `golang.org/x/image` / `golang.org/x/text` including Go fonts. Their respective upstream licenses and notices apply. Dependencies are not vendored; anyone redistributing a compiled HUD should include the relevant license notices.

- [Go license](https://go.dev/LICENSE)
- [golang.org/x/image license](https://go.googlesource.com/image/+/refs/heads/master/LICENSE)
- [golang.org/x/text license](https://go.googlesource.com/text/+/refs/heads/master/LICENSE)
- [Open-Meteo weather data and API](https://open-meteo.com/): optional access only when the clock dashboard is active, subject to the provider's terms.

## Português

O HUD, os utilitários originais e a documentação original usam MIT. Os dois scripts de patch acima preservam as licenças upstream indicadas. Componentes de terceiros permanecem sob suas próprias licenças, e os blobs proprietários devem ser obtidos do próprio dispositivo. Este projeto não é afiliado à Samsung ou aos projetos upstream.

## Photographs

The photographs in `docs/photos/` were supplied by the project maintainer for public display. The project software and original written documentation are MIT-licensed; the photographs are presented separately as evidence of the working prototype.
