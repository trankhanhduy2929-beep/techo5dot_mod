# hassmic_rcpi: the Wi-Fi motion module

The Dot 2's and Echo 2nd gen's MediaTek gen2 Wi-Fi driver keeps the receive level (RCPI) of the
frames from the access point but only reports it for beacons, which the firmware filters once the
station is connected. This module hooks `nicRxProcessDataPacket` and exposes the level of the last
frame in `/proc/hassmic_rcpi`, where `echod`'s Wi-Fi motion feature reads it.

It is hassmic's module (GPL-2.0; `hassmic_rcpi.c` and `Kbuild` are from
https://github.com/HuskerMinion/homeassistant), built against kernel.org 3.18.19 with the Echo's
`/proc/config.gz` and AOSP's arm-eabi-4.8. TECHO5's kernel is built from the same Amazon source and
reports the same `vermagic` (`3.18.19`), so the prebuilt module loads on it unchanged. It was loaded
and read on a Dot 2 running TECHO5 v1.0.75: `insmod` hooks `nicRxProcessDataPacket` and
`/proc/hassmic_rcpi` has `RCPI RX0`, `AGE`, `FRAMES` and `KIND`.

The prebuilt `hassmic_rcpi.ko` is placed at `usr/local/lib/hassmic_rcpi.ko` in the custom root
filesystem; `echod` loads it the first time Wi-Fi motion is switched on. It has no `module_exit`, so
it stays until the next reboot; that is deliberate (unpatching a hooked function under a running
receive path is worse than leaving it).

To rebuild against a kernel tree:

    make -C <kernel-tree> O=<kernel-out> M=tools/linux/kmod ARCH=arm \
         CROSS_COMPILE=$HOME/toolchain/arm-eabi-4.8/bin/arm-eabi- modules

The module's parameters (`hook_sym`, `hook_insn`, `rfb_hdr`, `hdr_rcpi`, `hdr_len`) exist for a
kernel whose receive path differs from the one it was worked out on; the Dot 2 and Echo 2nd gen need
none. The output is `hassmic_rcpi.ko`, to be copied to `build/custom/` and into the image.
