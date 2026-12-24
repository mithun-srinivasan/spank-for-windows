# Contributing

## Set up

Install [Go](https://go.dev/dl/) 1.22+ and 64-bit
[MinGW-w64](https://github.com/brechtsanders/winlibs_mingw/releases/latest),
extracted to `C:\mingw64` with `C:\mingw64\bin` first on your PATH. Fyne needs a
C compiler. Check that you have the right one:

```powershell
gcc -dumpmachine   # must start with x86_64
```

The older MinGW.org compiler prints `mingw32` and can't build this app.
`build.bat` looks for a 64-bit compiler by itself, but the `go` commands below
use whichever comes first on your PATH.

```powershell
go run . -autostart
go vet ./...
go test ./...
```

The first build compiles Fyne's C code and can take 15 minutes on a slow laptop.
Later builds take seconds. If it runs out of memory, add `-p 1` to build one
package at a time.

## How it works

```text
microphone -> sensor -> engine -> detector: is this a slap?
                          |
                          +--> audio: play a clip
                          +--> window or terminal: show it
```

| Path | Job |
| --- | --- |
| `main.go`, `options.go` | Startup, flags and headless mode |
| `gui.go`, `meter.go`, `theme.go` | The window |
| `engine/` | Applies the cooldown, counts slaps and picks what to play |
| `detector/` | Decides whether a peak is an impact |
| `sensor/` | Reads microphone peaks through WASAPI |
| `audio/` | The embedded clips and their player |
| `console_windows.go` | Prints to the terminal from a windowed app |
| `uninstall_windows.go` | Removes a copy installed by `build.bat` |

A peak counts as a slap when it is:

1. at or above the sensitivity threshold;
2. at least twice the average of the previous 10 packets, about 100 ms;
3. past the cooldown since the last slap; and
4. not while a clip is playing, unless that setting is off.

Rules to keep in mind:

- Engine callbacks run on background goroutines. Wrap anything that touches the
  window in `fyne.Do`.
- Every meter redraw repaints the whole window, so avoid redrawing for changes
  nobody would notice.

## Change the clips

Put MP3 files in `audio/pain`, `audio/sexy` or `audio/halo` and rebuild. Sexy
plays its files in name order as the slaps build up; the others are random.
`go test ./audio` checks that every clip decodes.

## Change the icon

After editing `icon.ico` or `resource.rc`, regenerate the embedded resources:

```powershell
windres -i resource.rc -o resource_windows_amd64.syso
```

## Update the screenshot

This draws the window without opening it:

```powershell
$env:SPANK_SCREENSHOT = "docs\screenshot.png"; go test -count=1 -run TestRender .
```

## Release

1. Update the version in `build.bat`, `FyneApp.toml` and `resource.rc`, then
   regenerate the resources as above.
2. Add the version to `CHANGELOG.md`.
3. Run `go vet ./...`, `go test ./...` and `build.bat --build-only`.
4. Open the new `spank.exe` and try a real slap.
5. Push to `main`, then create a GitHub release with a tag such as `v1.2.0` and
   attach `spank.exe`.
