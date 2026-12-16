# Outpost Phoenix

Standalone desktop client for **Outpost Server** (`outpost-server`).

Phoenix is a fork of [Outpost](https://github.com/angelolandingin-dev/outpost) that runs fully independent of Output Messenger and of Outpost:

| | Outpost | Outpost Phoenix |
| --- | --- | --- |
| Config | `%APPDATA%\om-receiver` | `%APPDATA%\outpost-phoenix` |
| Profile / history | Output Messenger's shared profile | `%APPDATA%\OutpostPhoenix\Profiles\<USER>` (own OM.db3 / OMLog.db3) |
| Default server | Output Messenger server | `127.0.0.1:15121` (your `outpost-server`) |
| Single-instance mutex | `Local\OutpostSingleInstanceMutex` | `Local\OutpostPhoenixSingleInstanceMutex` |
| Taskbar AppUserModelID | `Outpost.Desktop.Client` | `OutpostPhoenix.Desktop.Client` |
| Window / tray classes | `Outpost*` | `OutpostPhoenix*` |
| Install folder | `%LOCALAPPDATA%\Outpost` | `%LOCALAPPDATA%\OutpostPhoenix` |
| Installer | `Outpost-Setup-vX.exe` | `Outpost-Phoenix-Setup-vX.exe` |

Because the profile root, windows, mutex, AUMID and install path are all distinct, Phoenix can run side by side with official Output Messenger and with Outpost without sharing files or fighting over the taskbar.

## Status

Early bootstrap: identity separation is complete; protocol/server work continues in [outpost-server](https://github.com/angelolandingin-dev/outpost-server). The client speaks the same XMPP-style protocol as Outpost; point it at `127.0.0.1:15121` or set the host/port in the login screen.

## Build

```powershell
go vet ./...
go test ./...
go build -tags desktop,production -trimpath -ldflags "-s -w -H windowsgui" -o dist/Outpost-Phoenix-windows-amd64.exe .
```

Releases are built on GitHub Actions from `v*` tags (`release.yml`). CI (`ci.yml`) runs JS syntax check, vet, tests and a Windows build on every push and PR.
