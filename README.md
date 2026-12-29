# Retrofabs Visual Menu

**Mega EverDrive Pro • Cross-platform installer 1.1 RC1**

[Download 1.1 RC1](https://github.com/retrofabs/Retrofabs-Visual-Menu/releases/tag/v1.1.0-rc.1) · [Previous Windows release](https://github.com/retrofabs/Retrofabs-Visual-Menu/releases/tag/v1.0.0-rc.2) · [Change history](CHANGELOG.md)

An independent, noncommercial edition based on [Mega Drive Visual Menu by hotdog-face](https://github.com/hotdog-face/mega-drive-visual-menu). Thank you to the original developer and contributors. Retrofabs adds a custom gallery, launch and return integration and desktop installation tools.

**Already running 1.0 RC2?** The console menu has not changed. No reinstall is needed.

## Pick your download

| Computer | Package |
| --- | --- |
| Windows x64 | Windows-x64.zip |
| Mac with Apple Silicon | Mac-AppleSilicon.zip |
| Mac with Intel processor | Mac-Intel.zip |
| Linux x86-64 or Steam Deck in Desktop Mode | Linux-x64.tar.gz |
| Linux ARM64 | Linux-arm64.tar.gz |

Choose the matching asset in the release. These are portable packages. No Python installation is required. The application opens a local control panel in your default browser.

> **Testing preview.** Windows tests used temporary card copies and synthetic artwork. Mac and Linux builds are cross-compiled. Native testing on Mac, Linux and Steam Deck, live downloads in this version and physical card testing are still needed. The packages are unsigned and not Apple-notarized.

## Install on a card

Back up the entire card first. Extract on your computer, launch Retrofabs, select the card root and choose **Check card**. Review the drive before confirming **Install menu**. For compatibility, optional artwork, privacy and recovery, read the [full installation instructions](INSTALL.md).

| Supported file | SHA-256 |
| --- | --- |
| Original stock | a9f75940c41d93e567208ccdea750ed84d371fdcdc5c40336c51ca16f1ec583a |
| Previous RC12 | 9d1e00db032afafc3bd329a19590514c2d37a11de16cff6598c28bbbe5a5b15a |
| Retrofabs RC2 | 6ccc12c671d27b81b55b2a75554fdcade77bcc87c929833f4d5caa7169fa92ee |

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

## Building the installer

The Go files at the repository root use only the standard library. With Go 1.27.5, run the following from the folder containing go.mod.

    go test ./...
    go build -trimpath -o Retrofabs .

For a Windows executable use Retrofabs.exe as the output name. Tests requiring the compatible OS run only when RF_OS points to your own verified local fixture. RF_LEGACY optionally supplies the RC12 menu. Never commit your firmware.

The attached Retrofabs-1.1-Source.zip additionally contains console source, assembly, legacy tools and build scripts. Build the console image from that archive with Build.ps1 and SGDK 2.11. The desktop build uses the four embedded bin files from the verified RC2 build.

## Credits

See [LICENSE](LICENSE) for the PolyForm Noncommercial terms and required notice, [LICENSE-KRIKZZ.txt](LICENSE-KRIKZZ.txt) for vendor code and font, and [GO-LICENSE.txt](GO-LICENSE.txt) for the Go runtime. No vendor firmware, ROMs or artwork collection are included in the installers.
