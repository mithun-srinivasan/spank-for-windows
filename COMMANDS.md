# Command line

## App flags

| Flag | Default | What it does |
| --- | --- | --- |
| `-mode` | `pain` | Clips to play: `pain`, `sexy` or `halo` |
| `-sensitivity` | `5` | How light a slap counts, 1 to 10 |
| `-min-amp` | | Exact loudness threshold, above 0 and up to 1; overrides `-sensitivity` |
| `-cooldown-ms` | `750` | Minimum gap between slaps |
| `-ignore-own-sound` | `true` | Ignore slaps while a clip is playing |
| `-autostart` | `false` | Start listening as soon as the window opens |
| `-headless` | `false` | Run without a window and print slaps |
| `-run-for` | | Stop after this long in headless mode, such as `30s` or `2m` |
| `-list-modes` | | Print the modes and exit |
| `-version` | | Print the version and exit |
| `-h` | | Show help |

In the window, flags take priority over the settings saved from last time.

```powershell
.\spank.exe -mode halo -autostart -sensitivity 6
```

spank.exe is a windowed app, so a terminal doesn't wait for it to finish. For
headless mode, use `Start-Process -Wait` to keep the terminal attached:

```powershell
Start-Process -Wait -NoNewWindow .\spank.exe '-headless -mode sexy -run-for 1m'
```

Headless mode exits with code 1 if the microphone fails, and 2 for a bad flag.

## Development

```powershell
go run . -headless -run-for 30s
go vet ./...
go test ./...
```

If the build runs out of memory, add `-p 1` to build one package at a time.

Manual release build:

```powershell
go build -ldflags="-s -w -H windowsgui -X main.version=1.1.0" -o spank.exe .
```

After changing `icon.ico` or `resource.rc`, regenerate the embedded resources:

```powershell
windres -i resource.rc -o resource_windows_amd64.syso
```

To save a picture of the window without opening it:

```powershell
$env:SPANK_SCREENSHOT = "ui.png"; go test -run TestRender .
```

When releasing, update the version in `build.bat`, `FyneApp.toml` and
`resource.rc`.
