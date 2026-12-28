<div align="center">

<img src="packaging/linux/kbdlight.png" alt="KbdLight logo" width="112" />

# KbdLight

**A keyboard lighting controller for Linux and Windows laptops, written in Go.**

Hardware auto-detection · Automatic driver setup · Effects that keep running in the background · GUI and CLI

<br />

![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Wails](https://img.shields.io/badge/Wails-3.2-DF0000?style=for-the-badge&logo=wails&logoColor=white)
![JavaScript](https://img.shields.io/badge/JavaScript-Vanilla-F7DF1E?style=for-the-badge&logo=javascript&logoColor=black)
![CSS](https://img.shields.io/badge/CSS-3-1572B6?style=for-the-badge&logo=css&logoColor=white)
![OpenRGB](https://img.shields.io/badge/OpenRGB-SDK-7C5CFF?style=for-the-badge)
![DKMS](https://img.shields.io/badge/DKMS-Kernel_Driver-FCC624?style=for-the-badge&logo=linux&logoColor=black)
<br />
![Linux](https://img.shields.io/badge/Linux-deb_|_tar.gz-FCC624?style=flat-square&logo=linux&logoColor=black)
![Windows](https://img.shields.io/badge/Windows-10_|_11-0078D4?style=flat-square&logo=windows11&logoColor=white)
![Arch](https://img.shields.io/badge/Arch-x86__64-555555?style=flat-square)

[Platforms](#-supported-platforms) · [Get Started](#-get-started) · [Features](#-features) · [Hardware](#-supported-hardware) · [Architecture](#%EF%B8%8F-architecture) · [CLI](#%EF%B8%8F-command-line) · [Troubleshooting](#-troubleshooting)

<br />

<img src="docs/screenshot.png" alt="KbdLight showing a single-zone RGB keyboard with effect and colour controls" width="820" />

</div>

---

## 🌐 Supported Platforms

| Platform | Versions | Architecture | Package | Status |
|---|---|---|---|---|
| 🐧 **Ubuntu and derivatives** | With WebKitGTK 4.1 (22.04+) | x64 | `.deb` | Developed on Zorin OS 18 |
| 🐧 **Fedora, Arch, openSUSE** | With WebKitGTK 4.1 | x64 | `.tar.gz` + `install.sh` | Not yet tested |
| 🪟 **Windows** | 10 and 11, with WebView2 | x64 | `Setup.exe` | Builds, not yet tested |

macOS and ARM computers are not supported.

---

## 🚀 Get Started

### 📦 1. Build the installers

You need **[Go](https://go.dev/dl/) 1.26 or newer**. No C compiler and no Node.js.

```bash
cd Keyboard-Lighting
./package.sh        # writes the installers to dist/
```

The Windows installer also needs [NSIS](https://nsis.sourceforge.io) (`makensis`). Without it, the Linux packages are still built.

### ⚡ 2. Install

<table>
<tr><th>System</th><th>Command</th></tr>
<tr><td>Ubuntu, Debian-based</td><td>

```bash
sudo apt install ./dist/kbdlight_1.4.0_amd64.deb
```

</td></tr>
<tr><td>Fedora, Arch, openSUSE</td><td>

```bash
tar -xzf dist/kbdlight-1.4.0-linux-amd64.tar.gz
./kbdlight-1.4.0/install.sh
```

</td></tr>
<tr><td>Windows</td><td>

Run `KbdLight-1.4.0-Setup.exe`

</td></tr>
</table>

### 🎨 3. Open KbdLight

Start it from your app menu.

> ⚠️ **Do not run it with `sudo`.** Settings and start-at-login would be saved for the root account instead of yours. KbdLight asks for your password itself when it needs it.

### 🔐 Secure Boot

With Secure Boot on, Linux only loads drivers signed with a key you have approved. KbdLight gives you a one-time password. **Write it down**, restart, and on the blue screen choose **Enroll MOK → Continue → Yes**, then type it. This is needed once per computer and cannot be automated.

---

## ✨ Features

| | Feature | Description |
|---|---|---|
| 🔍 | **Hardware detection** | Recognises on/off, single-colour, single-zone RGB, multi-zone RGB and per-key RGB keyboards, and shows only the controls that fit. |
| 🧪 | **Zone test** | **Detect zones** lights each zone differently and saves your answer, for firmware that reports zones wrongly. |
| 🛠️ | **Automatic setup** | Installs the driver or permission your machine lacks, after you enter your password. |
| 🌈 | **Effects** | Static, breathing, colour cycle and wave, with brightness and speed. |
| 🌙 | **Runs in the background** | Closing the window leaves effects running in the tray. |
| 🔁 | **Start at login** | Restores your lighting when you sign in. Can be switched off. |
| 🔌 | **Reconnects** | Notices when a keyboard appears or stops responding and connects again. |
| ⌨️ | **Live preview** | An on-screen keyboard shows the effect as you change it. |
| 💻 | **Command line** | A `kbdlight` tool for scripts and terminals. |

---

## 🧩 Supported Hardware

No program can drive every keyboard, because each maker has its own interface. KbdLight works where one of these can reach the lighting:

| Driver | OS | Covers | Tested on real hardware |
|---|---|---|---|
| 🐧 **Linux kernel LEDs** | Linux | Laptops whose kernel driver exposes a keyboard backlight | ✅ HP Victus 16 (`8BD5`) |
| 🔴 **[hp-rgb-lighting](https://github.com/omenspace/hp-rgb-lighting)** (bundled) | Linux | HP Omen and Victus | ✅ HP Victus 16 (`8BD5`) |
| 🔵 **HP firmware (WMI)** | Windows | HP Omen and Victus, four-zone RGB | ❌ |
| 🌈 **[OpenRGB](https://openrgb.org)** SDK | Both | RGB keyboards that OpenRGB supports | ❌ |

On Linux, KbdLight also tries the drivers that ship with the kernel for the laptop's maker: **Lenovo, Dell, ASUS, Apple, System76, Google, Framework, Samsung, Sony, Toshiba / Dynabook, LG and MSI**. These have only been tested against simulated hardware, and not every model has a controllable backlight.

<details>
<summary><b>What automatic setup changes on your system</b></summary>

<br />

| If the machine lacks | KbdLight does this |
|---|---|
| The HP Omen / Victus driver | Builds it with DKMS into `/usr/src/hp-rgb-lighting-2.8.2` and loads it at boot (`/etc/modules-load.d/`) |
| A driver that ships with Linux | Loads it and keeps it for future boots |
| Permission to change colours | Writes `/etc/udev/rules.d/60-kbdlight.rules` for your user group |
| Any detected keyboard | Installs OpenRGB, where the package manager or `winget` offers it |

The HP driver is skipped on board `8EDF`, where querying the keyboard cuts power to hardware. If you cancel the password prompt, **Set up my keyboard** in the app tries again.

</details>

> 🔒 The bundled HP driver is third-party kernel code and runs with full system access. KbdLight never downloads drivers from search results: it only uses its bundled driver, the kernel's own drivers and your package manager.

---

## 🏗️ Architecture

```mermaid
flowchart LR
    U([👤 User]) --> UI[Web UI<br/>HTML · CSS · JS]
    U --> CLI[kbdlight CLI]
    UI <-->|Wails bindings| SVC[Lighting service<br/>Go]
    SVC --> CTL[Controller<br/>effects · settings]
    CLI --> CTL
    SVC --> SYS[System setup<br/>pkexec · DKMS · udev]

    CTL --> DRV{Drivers}
    DRV --> SYSFS[Linux kernel LEDs]
    DRV --> HP[HP WMI · Windows]
    DRV --> ORGB[OpenRGB SDK]

    SYSFS --> KB[(⌨️ Keyboard)]
    HP --> KB
    ORGB --> KB
```

**Key design decisions**

- **One small interface for hardware.** A driver only has to describe its keyboard and apply colours and brightness. Effects, layouts and settings are shared.
- **No root for daily use.** The app runs as you. Only setup runs as root, through `pkexec`.
- **Pure Go builds.** Linux and Windows binaries are built without a C compiler, and the UI needs no Node.js.
- **Cautious with firmware.** Effects are rate-limited, and each driver sets its own maximum frame rate.

---

## ⌨️ Command Line

```bash
kbdlight -list                                  # show detected keyboards
kbdlight -color '#ff0000' -brightness 60        # solid colour
kbdlight -effect breathing -speed 7             # effect, Ctrl+C to stop
kbdlight -identify                              # light each zone differently
kbdlight -layout single                         # save how many zones you saw
```

| Flag | Values | Default |
|---|---|---|
| `-effect` | `static`, `breathing`, `cycle`, `wave`, `off` | `static` |
| `-color` | `#rrggbb`, comma separated for several zones | `#ffffff` |
| `-brightness` | `0` to `100` | `100` |
| `-speed` | `1` to `10` | `5` |
| `-layout` | `auto`, `multi`, `single`, `white` | saved choice |
| `-device` | Device ID from `-list` | first found |

---

## ⚙️ Configuration

| Setting | Where |
|---|---|
| Saved lighting (Linux) | `~/.config/kbdlight/settings.json` |
| Saved lighting (Windows) | `%AppData%\kbdlight\settings.json` |
| `OPENRGB_ADDR` | Address of an OpenRGB server, default `127.0.0.1:6742` |

On Windows, KbdLight runs as Administrator because the HP firmware interface requires it.

---

## 🧑‍💻 Development

```bash
./build.sh              # Linux and Windows binaries in bin/
./build.sh linux        # Linux only
./build.sh windows      # Windows only
CGO_ENABLED=0 go test -tags purego,gtk3 ./...
```

**Adding a driver:** implement `light.Device` (`Info` and `Apply`) in `internal/driver` and return it from `platformDevices`.

### 📁 Project Structure

```
Keyboard-Lighting/
├── main.go                  # window, tray, single instance
├── service.go               # API used by the UI, setup and reconnect
├── build.sh                 # builds the binaries
├── package.sh               # builds the installers
├── cmd/kbdlight/            # command-line tool
├── frontend/                # UI: HTML, CSS and JavaScript
├── internal/
│   ├── light/               # colours, effects, layouts, controller
│   ├── driver/              # Linux LEDs, HP WMI, OpenRGB
│   └── system/              # driver setup, catalogue, start at login
├── packaging/
│   ├── linux/               # .deb scripts, desktop entry, udev rule, icon
│   └── windows/             # NSIS installer
├── third_party/             # bundled HP kernel driver (GPL-2.0-or-later)
└── scripts/                 # manual HP driver install and removal
```

---

## 🩺 Troubleshooting

| Problem | What to do |
|---|---|
| `go: not found` | Add Go to your `PATH`. `build.sh` also looks in the usual install folders. |
| No keyboard found | Press **Set up my keyboard**, then **Rescan**. |
| Driver installed but no lighting (HP) | Check `sudo dmesg \| grep -i hp.rgb` |
| Wrong number of zones | Press **Detect zones** and answer what you see. |
| Nothing resumes after login | Start KbdLight without `sudo` and check **Start at login** is on. |

### 🗑️ Uninstall

```bash
sudo apt remove kbdlight                      # Ubuntu package
sudo ./scripts/hp-driver.sh uninstall         # HP driver set up by the app
```

Then delete `~/.config/kbdlight` and `~/.config/autostart/kbdlight.desktop`.

---

## 🛠️ Tech Stack

<table>
<tr>
<td valign="top" width="50%">

**Backend**
- Go 1.26
- Wails 3 (pure-Go Linux build with GTK 3 and WebKitGTK 4.1)
- D-Bus and `logind` for brightness
- COM / WMI through `go-ole` on Windows
- DKMS, udev and `pkexec`

</td>
<td valign="top" width="50%">

**Frontend and packaging**
- HTML, CSS and vanilla JavaScript
- Wails runtime bindings and events
- `dpkg-deb` for Linux
- NSIS for Windows

</td>
</tr>
</table>

---

## 📄 License

KbdLight is released under the [MIT License](LICENSE). The bundled [hp-rgb-lighting](third_party/hp-rgb-lighting/LICENSE) driver is © Yunus Emre Yılmaz, under GPL-2.0-or-later.

<div align="center">
<br />

Made with ❤️ by **Varshit Tyagi**

⭐ Star this repo if you find it useful!

</div>
