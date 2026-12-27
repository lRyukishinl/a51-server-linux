# A51 Server Linux

**Windows companion:** [A51 Server Manager](https://github.com/lRyukishinl/a51-server-manager) — SSH/SFTP dashboard, guided connection and private VPN support.

[Português](README.md) · [Installation & usage guide (Portuguese)](docs/quick-start.md) · [Native build notes](docs/build-native.md)

**Give a retired Samsung Galaxy A51 a second life as a native ARM64 Linux home server.** Experimental v0.2.1-alpha, tested on only the SM-A515F (Galaxy A51 4G, Exynos 9611, 4 GB/128 GB). Built on postmarketOS/Nura, Alpine Linux and OpenRC, with a lightweight Go framebuffer dashboard.

![Real Galaxy A51 running the monitor dashboard](docs/photos/monitor-real.jpg)

## Real hardware

Photographs taken by the project maintainer on December 26, 2026, shown without visual modification. The monitor and clock photos show instant readings around 0.5% CPU and 387–392 MiB used RAM.

![Real full-screen clock dashboard on the Galaxy A51](docs/photos/clock-real.jpg)

The dashboard renderings below use sample data.

**Headless Linux:** there is no conventional desktop environment, X11, Wayland or Android interface. Administration is via console/SSH. The only visual interface supplied by this project is an **optional framebuffer monitoring HUD**. Linux and the server workloads run independently of the HUD; it does not need to be installed or started.

## Features

- Native ARM64 Linux, no Android running in the background.
- SSH over USB and Wi-Fi; LAN firewall and always-on server configuration.
- Optional Docker/Compose and PostgreSQL, validated with synthetic workloads.
- Optional HUD with four dashboard modes: monitor, full-screen clock, network and health. CPU/RAM history, disk, local connection type (Wi-Fi/USB/Ethernet), active Wi-Fi SSID when confirmed, network traffic, SSH, temperatures, battery, uptime and zRAM.
- Touch controls, two landscape orientations and portrait, brightness, persistent settings, confirmed shutdown/reboot.
- Automatic display sleep on external power loss, temporary 30-second battery preview, restore the previous display preference when power returns.
- Optional 80% battery charge limit, depending on the device driver. Battery voltage/current and an advisory low-voltage warning do not replace SOC validation.
- Incremental framebuffer refresh, cached clock digits and automatic recovery if the boot console overwrites the HUD.
- Optional adaptive CPU frequency ceilings for the Exynos 9611 LITTLE/BIG clusters, with a conservative thermal policy and native kernel protections left intact. [Compatibility, setup and measurements (Portuguese)](docs/cpu-profile.md).

| Clock | Health |
|---|---|
| ![Clock](docs/screenshots/clock.png) | ![Health](docs/screenshots/health.png) |

## Real device measurements (December 26, 2026)

| Test | Observed |
|---|---:|
| OS usable RAM / idle Linux RAM | 3.49 GiB / 382 MiB |
| Root filesystem available | 101.8 GiB |
| Reboot to Wi-Fi SSH | 44 s |
| HUD awake / sleep resident memory | 17.5 / 6.3 MiB |
| Total system CPU awake / sleep | 0.56% / 0.28% |
| Clock dashboard (66 s sample) | 0.49% total CPU |
| PostgreSQL synthetic benchmark | 4,388.65 TPS, zero failures, 1.823 ms mean |
| Display sleep after unplugging | approximately 5 s, physical test |
| Battery preview using Power | 30 s, physical test |
| Go unit tests on real A51 | 26 passed |

Measurements were taken during progressive HUD optimizations at rest, using one device; not guaranteed capacity or production load. PostgreSQL test was a disposable isolated 100,000-row, 8-client, read-only pgbench. See [full results](docs/server-readiness.md).

## Possible workloads

Lightweight local websites and APIs, PostgreSQL or SQLite, home automation, DNS, private Git and file services, monitoring, bots and small game backends. Only SSH, a lab HTTP container and synthetic PostgreSQL have been validated; the other workloads require compatibility and load tests. See [full feature and use case list (Portuguese)](docs/features.md).

## Getting started

Read the [native build notes](docs/build-native.md) first; follow the [usage guide](docs/quick-start.md) for setup, SSH, Wi-Fi, the dashboard and optional container tests. The documentation is primarily Portuguese.

This repository distributes **source and documentation only**. No proprietary firmware, recovery binaries, installation images or secrets are provided. Bootloader unlocking wipes data and may permanently affect Knox. Do not use this build on other A51 variants.

**Security note:** the downstream 4.14 kernel is old and no longer supported upstream. Testing was performed on a local network; users are free to choose their workloads and deployment environment. For external access, consider kernel security, network isolation, firewall rules, authentication, backups and workload reliability. See [SECURITY.md](SECURITY.md).

Original code/documentation are [MIT](LICENSE), with upstream patch helpers under their respective GPL licenses ([notices](THIRD_PARTY_NOTICES.md)). Thanks to postmarketOS/Nura, Alpine Linux, TWRP, the A51 port contributors, Go, and Open-Meteo.

**Portrait mode (sample data):**

![Four portrait dashboards](docs/screenshots/portrait.png)
