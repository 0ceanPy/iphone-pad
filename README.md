# Pocket Pad 2.4

English · [简体中文](README.zh-CN.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

Use Safari on an iPhone as a trackpad, keyboard and presentation remote for a Mac or Windows PC on the same private IPv4 subnet. The desktop app serves the controls locally. No phone app or cloud account is required. The interface is in Simplified Chinese.

## Downloads

Open [Build Pocket Pad](https://github.com/0ceanPy/iphone-pad/actions/workflows/build.yml), select a successful main run and download the macOS or Windows artifact. Sign in to GitHub for these 30-day builds. Extract the outer archive, then the ZIP for your processor and connection mode. Choose HTTPS by default.

Pushes, pull requests and manual runs build both platforms. Pushing a version tag such as `v2.4.0` also publishes six ZIP files and `SHA256SUMS.txt` under [Releases](https://github.com/0ceanPy/iphone-pad/releases). Mac builds are universal and ad hoc signed. Windows executables are unsigned.

## Get started

1. Download or [build the desktop app](#build) and run the HTTPS version. On macOS, move Pocket Pad.app to Applications and grant Accessibility access. On Windows, choose the executable for your CPU. Allow inbound connections only on a trusted private network.
2. Check the address on the local pairing page. Scan its QR code with the iPhone camera or open the displayed address in Safari and enter the eight-digit code. If Safari warns about the self-signed certificate, compare its SHA-256 fingerprint with the one shown on the computer. Stop if you cannot verify it.
3. Slide one finger to move the pointer and tap to click. Bookmark the page after pairing. Close the desktop pairing page and keep the tray app running.

HTTPS uses port 8443 by default. Direct uses HTTP on port 8080. Both reuse the last successful port when available and select another free port if necessary. Check the tray menu for the current address.

**Direct mode is unencrypted.** Someone on the network could intercept input or change the page and take control of your computer. Avoid sensitive input and use HTTPS whenever possible.

## Controls

| Tab or control | How to use it |
| --- | --- |
| 触摸板 · Trackpad | Tap with two fingers to right-click. Hold to drag, scroll with two fingers, pinch to zoom or swipe with three fingers to switch desktops. |
| 快速切换 · App switcher | Tap to switch back. Hold and slide horizontally to choose an app, then release. |
| 键盘 · Keyboard | Send composed text or select modifiers and a physical key. Function keys, symbols, navigation and a number pad are available. |
| 剪贴板 · Clipboard | Transfer up to 32 KiB of plain text per action. To read the desktop clipboard, enable 本次允许手机读取剪贴板 in the tray first. Paste manually if Safari blocks clipboard access. |
| 媒体 · Media | Adjust volume and control playback. Track details and seeking depend on the Windows media session or Music and Spotify on Mac. Allow Automation on Mac if prompted. For compatible web video, focus the player before enabling J/L/F shortcuts. |
| 演示 · Slides | Focus desktop PowerPoint. Start from the beginning or current slide, advance, use the laser pointer, blank the screen or run a phone-side timer. |
| 更多 · More | Configure gestures and save up to 24 custom key combinations per browser origin and platform. |
| Address at the top | Save and switch between computers by private IPv4 address. Pair each one separately. Switching reloads the page and resets the timer. |

## Reconnect and troubleshoot

Each mode remembers one browser identity. The page retries when the network returns. Check the computer before repeating an interrupted action. A new address, port, browser or cleared site storage can require pairing again. Use 撤销设备并重置配对 in the tray to revoke the old device and generate a new code.

If the phone cannot connect, check guest Wi-Fi isolation, VPNs, the firewall and the selected adapter. Use 切换到下一网卡 to change adapters. Elevated Windows apps and secure desktops may reject simulated input. On Mac, recheck Accessibility permission after an update.

Login startup is optional. Disable 登录时自动启动 before moving or removing the app. Quit the tray app to stop listening.

## Build

Use Go 1.27.5 as specified in go.mod. Mac builds require macOS with Xcode Command Line Tools. The universal app targets macOS 15 or later on Intel and Apple silicon. Local builds use ad hoc signing and are not notarized.

```sh
./build-mac.sh
./build-mac.sh direct
./build-windows.sh
```

The scripts write to `dist/`. The Windows script builds x64 and ARM64 from a POSIX shell. On Windows, build for your local architecture in PowerShell with the following commands.

```powershell
go build -trimpath -ldflags="-H=windowsgui" -o iphone-pad.exe .
go build -trimpath -tags direct -ldflags="-H=windowsgui" -o iphone-pad-direct.exe .
```

## License

[MIT](LICENSE). Keep the [third-party notices](THIRD_PARTY_NOTICES.txt) with redistributions.
