# spank-for-windows

![spank-for-windows logo](logo.jpg)

[![Latest release][badge-release]][releases-latest]
[![MIT License][badge-license]][license-link]
![Go version 1.22+][badge-go]

Slap your laptop, it yells back.

spank-for-windows is a Windows-native derivative of the original spank project,
with a desktop UI built using Go and Fyne.

Inspired by: [taigrr/spank][upstream]

## What this app does

- Listens to the default microphone for short, sharp spikes in loudness.
- Plays a clip for each slap, in one of three modes:
  - Pain: a random cry of pain
  - Sexy: builds up the more you slap within five minutes
  - Halo: a random Halo death sound
- Shows the live microphone level against the slap threshold, so you can set
  the sensitivity by eye.
- Remembers your mode and sensitivity.

Audio is measured in memory and never recorded or sent anywhere.

## Install

1. Download spank.exe from the [latest release][releases-latest]. That file is
   the whole app.
2. Run it. If Windows SmartScreen appears, click **More info**, then
   **Run anyway**.
3. Click **Start listening**, pick a sound mode and give the laptop a light tap.

## Build from source (Windows)

You need:

- Windows 10 or newer
- [Go](https://go.dev/dl/) 1.22+
- 64-bit GCC ([MinGW-w64](https://github.com/brechtsanders/winlibs_mingw/releases/latest))

To build, install to `%LOCALAPPDATA%\Spank` and create shortcuts:

```bat
build.bat
```

To only build spank.exe:

```bat
build.bat --build-only
```

See [COMMANDS.md](COMMANDS.md) for the app's command-line flags and the manual
build and test commands.

## Setting the sensitivity

While the app is listening, the bar shows how loud the microphone is and the
white line marks the slap threshold.

- Sounds trigger too often: move the slider towards "Hard slaps only", until
  normal noise stays left of the line.
- Slaps are missed: move it towards "Light taps", until your slaps pass the line.

The microphone also hears the app's own clips, so slaps are ignored while one is
playing. If you use headphones, you can turn that off for faster slapping.

## Troubleshooting

### Slaps are never detected

- If the bar doesn't move, check the default input device in Windows sound
  settings.
- Allow desktop apps to use the microphone under Settings > Privacy & security >
  Microphone.
- Turn off noise suppression for the microphone, which can filter out slaps.

### Slaps are counted but there is no sound

Check the default output device, then restart the app.

### The build says 64-bit GCC was not found

The older MinGW.org compiler is 32-bit and can't build this app. Extract
MinGW-w64 to `C:\mingw64` and run build.bat again.

## Project structure

- main.go, options.go: startup, command line and headless mode
- gui.go, meter.go, theme.go: the window
- engine/: turns microphone levels into slaps and slaps into sound
- detector/: decides what counts as a slap
- sensor/: microphone capture through WASAPI
- audio/: the clips and their player
- build.bat: build and install script

## Attribution and license

This repository is licensed under MIT.

Final release note:

- This final release is vibecoded with Claude assistance.
- Thanks to Anthropic and Claude for helping accelerate iteration.

- Original work: taigrr (spank)
- Derivative Windows implementation: spank-for-windows contributors

See LICENSE for the full license text and attribution terms.

## Disclaimer

This is an independent derivative work and is not affiliated with the original project maintainers.


[badge-release]: https://img.shields.io/github/v/release/mithun-srinivasan/spank-for-windows?label=release
[badge-license]: https://img.shields.io/github/license/mithun-srinivasan/spank-for-windows
[badge-go]: https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go
[releases-latest]: https://github.com/mithun-srinivasan/spank-for-windows/releases/latest
[license-link]: https://github.com/mithun-srinivasan/spank-for-windows/blob/main/LICENSE
[upstream]: https://github.com/taigrr/spank
