# Retrofabs Visual Menu

**Mega EverDrive Pro â€¢ Alternate edition 1.0.0-rc.2 â€¢ Windows x64**

Retrofabs is an independent, noncommercial edition of [Mega Drive Visual Menu](https://github.com/hotdog-face/mega-drive-visual-menu). The console menu builds on RC12 and adds a small Retrofabs footer across all twelve themes. The Windows setup tool installs the menu and downloads matching artwork in one operation. No affiliation with Krikzz or Sega.

**Original developer · [hotdog-face](https://github.com/hotdog-face/mega-drive-visual-menu)**  
Thank you to the original author and contributors for the visual menu and artwork tools. Retrofabs builds on that work with an alternative gallery, launch and return changes and a standalone Windows installer.

[Windows releases](https://github.com/retrofabs/Retrofabs-Visual-Menu/releases) · [Version history and credits](CHANGELOG.md) · [Installation](#install-on-a-card) · [Recovery](#recovery-and-testing)

> **Release candidate** — Back up your card first. RC12 was tested on hardware. The RC2 installer and watermarked build still need physical cartridge acceptance.

## Using the menu

Press **A** to open a folder or play, **B** to go back, **C** to toggle Favorites and **Start** for Settings. Select Classic menu to enter the original OS. Use **B+C** there to return. Stock settings and in-game overlays belong to the cartridge firmware.

These are 320 × 224 software renders of the Retrofabs menu using sample game lists and artwork. They illustrate the interface rather than a recording of console output. Game images belong to their respective owners. The installer includes no ROMs or downloaded artwork.

| | |
|---|---|
| **Main menu**<br>![Main menu](list0.png) | **Game browser**<br>![Game browser](test3.png) |
| **Favorites**<br>![Favorites](list1.png) | **Recently played**<br>![Recently played](list2.png) |

## Settings

| | |
|---|---|
| **Theme**<br>![Theme](settings0.png) | **Screensaver**<br>![Screensaver](settings1.png) |
| **Intro & sounds**<br>![Intro & sounds](settings2.png) | **Classic menu entry**<br>![Classic menu entry](settings3.png) |
| **Back**<br>![Back](settings4.png) |

## All twelve themes

| | |
|---|---|
| **Black & Gold**<br>![Black & Gold](test0.png) | **Sega Classic**<br>![Sega Classic](test1.png) |
| **Neon Nights**<br>![Neon Nights](test2.png) | **Mega Drive 1988**<br>![Mega Drive 1988](test3.png) |
| **Sunset Drive**<br>![Sunset Drive](test4.png) | **Vintage CRT**<br>![Vintage CRT](test5.png) |
| **Minimal**<br>![Minimal](test6.png) | **Arcade Classics**<br>![Arcade Classics](test7.png) |
| **Cobalt GP**<br>![Cobalt GP](test8.png) | **Titanium**<br>![Titanium](test9.png) |
| **Night Circuit**<br>![Night Circuit](test10.png) | **PAL Box Art**<br>![PAL Box Art](test11.png) |

## Install on a card

1. Back up your card on your PC. Insert your Mega EverDrive Pro SD card into the reader.
2. Run Retrofabs-Setup.exe from the Windows release. It needs Windows x64 with .NET Framework 4.8. No Python, administrator access or separate artwork pack is required. This release is unsigned.
3. Check the selected drive, choose **Install** and confirm. Leave artwork enabled for automatic downloads. Keep the card connected until processing finishes. Use **Stop downloads** to end artwork processing after active requests finish.
4. Safely eject the card. With the console powered off, insert it into the cartridge and test startup.

**Check** is read-only. Installation requires your own compatible MEGA/megaos.dat or the tested RC12 build with its matching MEGA/krikzz-os.dat backup. An unsupported hash or conflicting helper stops setup. Do not rename another firmware to force installation.

| Supported file | SHA-256 |
| --- | --- |
| Original stock | a9f75940c41d93e567208ccdea750ed84d371fdcdc5c40336c51ca16f1ec583a |
| Previous RC12 | 9d1e00db032afafc3bd329a19590514c2d37a11de16cff6598c28bbbe5a5b15a |
| Retrofabs RC2 | 6ccc12c671d27b81b55b2a75554fdcade77bcc87c929833f4d5caa7169fa92ee |

Setup verifies MEGA/krikzz-os.dat, builds VMOS6.DAT, VMCLASS.DAT and VMCD10.DAT locally in VMENU, then activates the menu. An RC12 upgrade also saves VMENU/Before-Retrofabs.bak. ROMs, settings and saves stay in place.

## Artwork and privacy

The installer scans game filenames, skips system folders and ignores BIN tracks beside CUE sheets. It requests public [Libretro thumbnail](https://github.com/libretro-thumbnails) catalogues and matching images from GitHub. Requests reveal selected titles and platforms. ROM contents and saves are never uploaded. Disable downloads to install offline.

Available artwork includes regular and small covers, a full-screen layout generated from the cover, screenshots and title screens. Existing files are preserved. A custom BOX cover takes precedence over generating a new SBOX. The installer creates a slideshow list for FULL pictures and only updates lists it can identify as its own.

Matching favours exact names, then similar names with matching regional tags. Different revisions can share artwork. Some games have no available match. Games with identical basenames share one artwork key. Network errors, GitHub rate limits or missing catalogues can interrupt downloads. Re-run Install to fill gaps. Local reports in %LOCALAPPDATA%\Retrofabs record misses. **Add covers** imports named 15Ã—20 BOX and 13Ã—18 SBOX VMA files from one folder. Name each file after its ROM without the last extension.

## Recovery and testing

**Restore stock** reactivates the verified stock OS and leaves auxiliary files in place. To revert specifically to RC12 after upgrading, back up the card, verify the RC12 backup hash above and copy that backup over MEGA/megaos.dat. If interrupted during a write, preserve pending save data and use your full PC backup if needed.

This is a pre-release. Temporary-folder tests cover stock install, RC12 upgrade, incompatible input, repeat installation, recovery and artwork. The new build still needs physical card tests. Verify cold boot, game launch, save retention, exit to the visual menu, B+C from Classic and Mega-CD console reset separately before general release.

## Build from source

On Windows x64 use .NET Framework 4.8, PowerShell and SGDK 2.11. From the repository root run

    ./Build.ps1 -ToolchainBin C:\sgdk\bin
    ./Windows.ps1 -Stock C:\fixtures\krikzz-os.dat
    ./out/Tests.exe C:\fixtures\krikzz-os.dat live C:\fixtures\RC12.dat

The last command optionally tests GitHub access and RC12 upgrade with your own local fixtures. Expected menu and helper hashes in windows/Setup.cs protect against accidental changes. The optional Python tools are separate from setup.

## Attribution

Original project by hotdog-face and contributors. Retrofabs modifications include styling, launch and return integration, setup and artwork tools. Retain the PolyForm Noncommercial 1.0.0 terms and required notice in LICENSE and the MIT notice in LICENSE-KRIKZZ.txt for vendor code and font. The same notices are embedded in the installer. No games, downloaded artwork collection, saves or vendor OS are distributed. Use artwork you have permission to use. Check third-party asset permissions before public distribution.
