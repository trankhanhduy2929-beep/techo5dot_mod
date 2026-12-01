> **Hướng dẫn tiếng Việt chi tiết A-Z:** [docs/HUONG-DAN-VI.md](docs/HUONG-DAN-VI.md)

# TECHO5 Dot mod

Custom TECHO5 Dot firmware for `trankhanhduy2929-beep`, built on the original TECHO5 Dot
(MIT, HuskerMinion) with these additions:

- ESPHome native API key **off by default**; add in Home Assistant with no key. The key can be
  turned on and set on the setup page (`Network -> Home Assistant API`).
- Wi-Fi motion sensor (RCPI kernel module), button shortcuts, ring night dim.
- Online updates from this repository, signed with this project's release key; the installer here
  trusts only those releases.

The source is a monorepo of the daemon (`techo5/`) and the Dot installer/rootfs tools
(`techo5-dot/`). Build instructions are the original ones (`techo5-dot/docs/building.md`).

## Install

```sh
git clone https://github.com/trankhanhduy2929-beep/techo5dot_mod
cd techo5dot_mod/techo5-dot
python3 tools/install-dot.py --release dot-v1.0.84
```

The installer finds the Echo Dot 2, backs up its boot partitions, downloads the signed release
from this repository, and installs it. Home Assistant discovers the Dot as an ESPHome device.

## Updates

Releases after `dot-v1.0.84` are offered in Home Assistant's update card, installed into the spare
slot and rolled back if they don't come up healthy. The release key's public half is in
`techo5/echod/internal/update/trust.go` and `techo5-dot/tools/techo5lib.py`; the private half is
**not** in this repository (see `scripts/fork-release.sh` in the original project for the flow).
