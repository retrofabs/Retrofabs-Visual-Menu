# Retrofabs Visual Menu 1.1 RC1

Desktop installer preview for Mega EverDrive Pro. Independent noncommercial adaptation of Mega Drive Visual Menu by hotdog-face.
https://github.com/hotdog-face/mega-drive-visual-menu

This release changes desktop setup only. The 12-theme console image is identical to 1.0 RC2. Existing RC2 users can keep their installation.

## Start

1. Make a complete backup of the SD card on your computer. For this preview, test on a spare copy.
2. Extract the package on your computer. Keep the card connected until verification finishes.
   - Windows x64 users can run Retrofabs.exe.
   - Mac users should pick Apple Silicon or Intel and open Retrofabs.app.
   - On Linux x64, Linux ARM64 or Steam Deck Desktop Mode (x64), extract the tar.gz and launch Retrofabs. If needed, open a terminal in that folder and run ./Retrofabs.
3. A local control panel opens in your default browser. Keep the program running. If launched from a terminal, you can also open the local address printed there. Do not share this address. Exit setup closes the service.
4. Select the card containing MEGA, or enter its absolute mount path. Example paths include J:\, /Volumes/EVERDRIVE and /run/media/deck/EVERDRIVE. Select Check card before installing.
5. Optionally enable artwork. Choose Install menu, verify the drive, then confirm. Safely eject after verification and insert the card with the console powered off.

These packages have no publisher certificate or Apple notarization. Security settings may prevent launch. Do not disable security protections. No Python, Go installation or administrator account is required to run a binary.

## Compatibility and recovery

A working stock installation with the following MEGA/megaos.dat SHA-256 is required, or RC12 or RC2 with the same verified MEGA/krikzz-os.dat stock backup.

a9f75940c41d93e567208ccdea750ed84d371fdcdc5c40336c51ca16f1ec583a

The program verifies the stock OS and creates VMOS6.DAT, VMCLASS.DAT and VMCD10.DAT locally. It backs up RC12 as VMENU/Before-Retrofabs.bak and checks the helper files before replacing the boot menu. Pending launch data, a conflicting helper or an unsupported build will stop setup. Do not remove pending data or rename unsupported firmware to force compatibility.

Restore stock reactivates the verified original and leaves auxiliary files alone. If an interrupted write prevents recovery, preserve pending saves and use your full backup.

## Privacy and testing

The browser interface listens only on the local computer. Artwork is optional and off by default. Matching title and platform requests go to Libretro thumbnail repositories on GitHub. Local saves and ROM contents are never uploaded. Existing covers and slideshow lists are preserved. Downloads may be incomplete because of naming differences or network limits. Run again to add missing artwork. Use artwork you are permitted to use.

Windows temporary-folder tests covered firmware guards, backup, repeat installation, restore, RC12 migration and synthetic artwork. Live artwork traffic in this edition, native macOS and Linux operation, Steam Deck and physical-card installation still need verification. This preview does not include the older Windows app's manual VMA importer or detailed report files.

Please report your OS, CPU, card filesystem and the first step that failed. Do not attach private data, game files or firmware.
https://github.com/retrofabs/Retrofabs-Visual-Menu/issues
