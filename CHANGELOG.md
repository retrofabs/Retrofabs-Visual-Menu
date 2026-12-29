# Retrofabs Visual Menu • Change history

[Back to the gallery](README.md) · [Original project by hotdog-face](https://github.com/hotdog-face/mega-drive-visual-menu)

The original project provides the visual browser, cartridge integration and artwork tooling that made this edition possible. Thank you to **hotdog-face** and the upstream contributors. Vendor code and font credits are in [LICENSE-KRIKZZ.txt](LICENSE-KRIKZZ.txt). The [original noncommercial licence](LICENSE) and its required notice are preserved.

## Cross-platform distribution

### 1.1.0-rc.1

- Added portable Windows x64, macOS Intel and Apple Silicon, Linux x64 and ARM64 packages. Steam Deck uses Linux x64 in Desktop Mode.
- Added a local browser control panel, detection of common card mount locations, manual path input and optional artwork downloads.
- Retained the RC2 console menu and existing stock firmware compatibility checks. Stock backup, RC12 rollback copy, helper generation, verified installation and stock recovery work locally.
- Added temporary-directory regression tests and offline artwork fixtures. Existing slideshow lists remain unchanged. See [testing limits](INSTALL.md) before using a card.

## Windows distribution

### 1.0.0-rc.2 • Previous Windows preview

- Added a Retrofabs footer in the existing tile space across twelve themes. Shortened controller hints to fit.
- Combined drive detection, firmware verification, local helper generation, backup, installation and optional artwork downloads in one Windows application.
- Added a verified upgrade path for the tested RC12 menu and a separate rollback copy.
- Added regional filename matching, local conversion to five artwork formats, slideshow generation, an option to stop downloads and per-run reports. Existing pictures are skipped on repeat runs.
- Added offline installation, local VMA import and licence viewing. The RC2 installer is unsigned. Retrofabs is the on-screen credit.
- Tested a temporary card layout, incompatible files, interrupted network access, repeated installs, RC12 upgrade, stock restoration and live OutRun artwork retrieval. Physical RC2 acceptance remains outstanding.

### 1.0.0-rc.1 • First standalone Windows package

Packaged the tested RC12 console image with a Windows drive selector, compatibility checks, backup, local helper creation, manual cover import and stock restoration. The first packaging experiment used a self-signed certificate. RC2 supersedes it.

## Console development builds

These earlier numbers identify internal builds. They are separate from the Windows distribution version. The summary draws on surviving build files and hardware feedback. Early experimental builds are unsuitable for installation.

| Build | Change and outcome |
| --- | --- |
| RC1 | Built a compatibility-first menu that handed game selection to the original OS. Added offline installer checks. |
| RC2 | Revised the stock OS handoff after compatibility errors. Starting a game could still require a second selection in Classic. |
| RC3 | Introduced a stock helper for direct game launch. Exiting a game still led back to Classic. |
| RC4 | Attempted to intercept return from a game. Hardware testing exposed a black screen. |
| RC5 | Reworked the return routine in RAM. A red screen on hardware prompted another revision. |
| RC6 | Revised the return path and verified the visual menu reopened after game exit on the test cartridge. |
| RC7 | Added the Classic return helper, main-page return work, read-only duplicate reporting and improved cover matching. The audit tools were development utilities. |
| RC8 | Introduced the expanded theme gallery. The first display build failed to show a menu on hardware. |
| RC8F | Corrected display activation and restored startup with the expanded themes. |
| RC9 and display fix | Refined staged picture loading, cancelled loads, palette handling, thumbnail rendering and letter-jump placement. |
| RC10 and display fix | Combined gallery improvements with a separate Mega-CD return helper that remounts the card. This concerns console reset, not a new CD controller shortcut. |
| RC11 | Switched menu text to a sharper pixel font, selected Mega Drive 1988 as the default and added Cobalt GP, Titanium and Night Circuit. |
| RC12 | Added the PAL Box Art grid, badge and cartridge styling. This was the hardware-tested baseline for the Windows packages. |

## Upstream improvements

The [upstream reset and picture-loading changes](https://github.com/hotdog-face/mega-drive-visual-menu/commit/8ec15ba663bb58a948514f628b64d44f9650c73b) informed the CD remount, interrupted-load handling and artwork transitions in this edition. The custom gallery uses its own layouts. This is an independent adaptation.
