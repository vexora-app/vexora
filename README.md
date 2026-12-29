# VEXORA

Windows and CS2 optimizer that changes only what it can undo and says how strong the evidence behind each tweak is.
One portable file: no installer, no account, no telemetry.

[Releases](../../releases) · [Code signing policy](#code-signing-policy) · [Privacy](#privacy)

**Status: early version. The interface is in English only for now.** Used on Windows 11 with an Intel CPU and an NVIDIA card. Windows 10, AMD and laptops are not tested yet.

## What it does

Simple mode shows one Home page plus Startup, Cleanup and History. Advanced mode shows everything:

| Page | What you get |
|---|---|
| Overview | Finds hardware and Windows problems and builds a plan for a profile: Balanced, Competitive or Maximum |
| Tweaks | 47 tweaks. Each one shows what it changes, why, the evidence (Measured or Not measured) and the risk. A separate tab finds leftovers of other optimizers (13 checks) and restores Windows defaults |
| Startup | Turns startup programs off the way Task Manager does |
| Cleanup | Caches and temporary files from a fixed list of folders (open files and links are skipped); installed programs with their own uninstallers and Store apps from a fixed list; large folders, view only |
| Network | Ping, DNS comparison, DNS switch with undo |
| Games | CS2: checks video settings and launch options, writes a managed config, copies your files first |
| Measure | The system before and after your changes, your own PresentMon or CapFrameX logs, and results of an open CS2 test |
| History | Every change with its old value. Undo one or all |

It also lists 13 popular "optimizations" it refuses to apply, with the reason for each.

## Numbers

VEXORA has **no before/after FPS measurements of its own yet**, so it does not promise any gain.
The figures in the app come from the open
[cs2kitchen data set](https://github.com/cs2kitchen/CS2-Optimisation-Guide-For-CS2): 299 CapFrameX captures on one PC
(Ryzen 7 9800X3D, RTX 5070 Ti), recomputed here from the raw frame times. Your PC will differ. Examples:

| Change | Average FPS | P1 (worst 1% of frames) | Verdict |
|---|---|---|---|
| CS2 kept off CPU core 0 | +2.2% | +7.2% | gain, on that CPU |
| Memory profile (EXPO/XMP) on | +0.9% | +2.3% | gain |
| Virtualization off | +15.0% | +0.7% | higher average, not smoother |
| Defender off | 0.0% | +0.2% | no effect |
| "Debloated" Windows | −0.7% | −1.8% | no effect |

When you compare your own logs, a verdict needs at least 3 runs per side and a difference above both 2% and two standard errors.

## Safety

- VEXORA changes system settings: the registry, services, power and boot options. Read a tweak before you apply it. Nothing is applied until you press the button.
- Administrator rights are requested at start. If you decline, the program opens in view mode.
- Before applying it can create a Windows restore point, and it tells you honestly if Windows refused to make one.
- The old value is saved before every change. If one part of a tweak fails, the whole tweak is rolled back. Each written value is read back.
- Only what is described in [`src/catalog.go`](src/catalog.go) and the other fixed lists in the source can be changed. Nothing is downloaded and run.
- **One tweak lowers Windows security** and is marked High risk: turning off VBS / Memory Integrity (part of the Maximum profile only). Most people should leave it alone.

## Install and remove

Download `Vexora.exe` from [Releases](../../releases) and run it. There is no installer. Windows 10 or 11, 64-bit;
if the Microsoft Edge WebView2 runtime is missing, the interface opens in your browser.

To remove it: open History, press "Undo everything", then delete `Vexora.exe` and the folder `%LOCALAPPDATA%\WinTuner`
(history of changes, measurements, copies of CS2 files). Undo first: that history is what makes undo possible.

### "Windows protected your PC"

Releases are not code-signed yet, so SmartScreen may warn you. Check the file before you run it:

```powershell
Get-FileHash .\Vexora.exe -Algorithm SHA256   # compare with SHA256SUMS.txt in the release
```

Each release also carries a GitHub build attestation (`gh attestation verify`), which shows that GitHub built the file from this source.

If the hash matches: More info → Run anyway. If it does not match, delete the file.

## Build

Go 1.27.5, Windows or any OS that can cross-compile. In `src`:

```
go test -tags fake .
go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o Vexora.exe .
```

Tests run on a model of Windows and never touch the real system. Releases are built by
[`release.yml`](.github/workflows/release.yml) from a tag with the same command. More in [CONTRIBUTING.md](CONTRIBUTING.md).

## Privacy

This program will not transfer any information to other networked systems unless specifically requested by the user or
the person installing or operating it.

- No telemetry, no account, no update check. The history of changes and measurements stay in `%LOCALAPPDATA%\WinTuner`.
- The Network page sends pings and DNS queries to your router and to public DNS servers (Cloudflare, Google and others shown on the page) only when you press the button.
- The interface talks to the program on `127.0.0.1` with a one-time key.
- The window is drawn by Microsoft Edge WebView2, a Windows component covered by the [Microsoft privacy statement](https://privacy.microsoft.com/privacystatement).

## Code signing policy

> Status: planned. The project has not been accepted by SignPath Foundation yet, and current releases are unsigned.

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

- Committers and reviewers: [halkinwork](https://github.com/halkinwork)
- Approvers: [halkinwork](https://github.com/halkinwork)
- Every release is built from a tag by GitHub Actions, and each signing request is approved by hand.
- Changes from other people are merged only after review. Accounts with write or signing access use multi-factor authentication.
- Privacy policy: see [Privacy](#privacy).

## License

Copyright (C) 2026 Halkin Work. [GPL-3.0-only](LICENSE), without any warranty.
Libraries inside the exe: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
Not affiliated with Microsoft, Valve or cs2kitchen.
