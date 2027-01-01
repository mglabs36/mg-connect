<p align="center"><img src="design/mg-connect.svg" width="120" alt="MG Connect"></p>

# MG Connect

[Türkçe](README.md)

Encrypted file, clipboard and notification sharing between iPhone, Android and Fedora KDE over the local network. No server, account or cloud service.

> **Status: 0.1.4, development release.** It passes the automated tests. It has also been tried on physical devices with Fedora KDE: file transfer and clipboard worked with an iPhone, and the connection worked with an Android phone. The user interface is currently Turkish only.

## What it does

- Finds devices with mDNS and, on Linux and Android, UDP broadcast. Pairs with a QR code or a six digit code confirmed on both sides, or by IP address.
- Sends files of any size with a queue, pause, resume after a dropped connection, speed, time left and SHA-256 verification.
- Shares the clipboard, text, links and an optional two-way sync folder that never deletes files.
- Shows Android notifications on the desktop. iOS does not let apps read other apps' notifications.
- Turns the phone into a remote for media, volume, slides, lock, screen off, sleep and commands you define on the computer.
- Shows a snapshot of the computer screen on the phone and the phone camera on the computer.
- Every paired device has its own permissions. Sensitive ones start switched off.

## Build

| Platform | Command |
|---|---|
| Core tests | `cd core && go test ./mgc` |
| Fedora RPM | `bash linux/packaging/rpm.sh` |
| Android | `cd android && ./gradlew assembleDebug` (needs Go and the NDK) |
| iPhone | `cd ios && bash zipa-once.sh && xcodegen generate`, then build in Xcode |

Detailed documents are in Turkish under [docs](docs): [installation](docs/KURULUM.md), [architecture](docs/MIMARI.md), [protocol](docs/PROTOKOL.md), [security](docs/GUVENLIK.md), [developer guide](docs/GELISTIRICI.md), [release notes](docs/SURUM_NOTLARI.md).

## License

[GPL-3.0-or-later](LICENSE). KDE Connect was studied as a reference; none of its code is used and the two are not compatible.
