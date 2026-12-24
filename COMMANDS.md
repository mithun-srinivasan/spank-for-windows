# Command line

```powershell
.\spank.exe -mode halo -autostart -sensitivity 6
```

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `-mode` | `pain` | Clips to play: `pain`, `sexy` or `halo` |
| `-volume` | `100` | Clip volume, 0 to 100 |
| `-sensitivity` | `5` | How light a slap counts, 1 to 10 |
| `-min-amp` | | Exact loudness threshold, above 0 and up to 1; overrides `-sensitivity` |
| `-cooldown-ms` | `750` | Minimum gap between slaps, in milliseconds |
| `-ignore-own-sound` | `true` | Ignore slaps while a clip is playing |
| `-autostart` | `false` | Start listening as soon as the window opens |
| `-headless` | `false` | Run without a window and print slaps |
| `-run-for` | | Stop after this long in headless mode, such as `30s` or `2m` |
| `-list-modes` | | Print the modes and exit |
| `-version` | | Print the version and exit |
| `-h` | | Show help |

In the window, flags take priority over saved settings. Headless mode doesn't
read saved settings.

Turn an on/off flag off with an equals sign: `-ignore-own-sound=false`.

## Sensitivity levels

Each level lowers the threshold by a quarter:

| Level | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Threshold | 0.160 | 0.120 | 0.090 | 0.068 | 0.051 | 0.038 | 0.028 | 0.021 | 0.016 | 0.012 |

## Headless mode

spank.exe is a windowed app, so a terminal doesn't wait for it to finish. Use
`Start-Process -Wait` to keep the terminal attached:

```powershell
Start-Process -Wait -NoNewWindow .\spank.exe '-headless -mode sexy -run-for 1m'
```

Each slap prints one line:

```text
[2026-01-01T21:04:05+05:30] slap #1
```

| Exit code | Meaning |
| --- | --- |
| 0 | Stopped by `-run-for` |
| 1 | The microphone failed |
| 2 | A flag was wrong |

Stopping with Ctrl+C may give a different code.
