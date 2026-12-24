# Spank for Windows

![Spank for Windows logo](logo.jpg)

[![Latest release][badge-release]][releases-latest]
[![MIT License][badge-license]](LICENSE)
![Go version 1.22+][badge-go]

Slap your laptop, it yells back.

A small Windows app that listens for slaps through the microphone and plays a
clip for each one. It is a Windows version of [taigrr/spank][upstream], built
with Go and Fyne.

<img src="docs/screenshot.png" alt="The Spank window: a slap count, a live microphone meter with a white threshold line, a stop button, and controls for sound mode and volume" width="400">

## Install

1. Download **spank.exe** from the [latest release][releases-latest]. That file
   is the whole app.
2. Run it. If Windows SmartScreen appears, click **More info**, then
   **Run anyway**. It appears because the app isn't code-signed.
3. Click **Start listening** and slap the laptop.

Needs 64-bit Windows 10 or newer and a microphone.

## Use

### Sounds

| Mode | What you hear |
| --- | --- |
| Pain | A random cry of pain |
| Sexy | Builds up the more you slap within five minutes |
| Halo | A random Halo death sound |

Click **Play a sample** to check a mode and its volume without slapping. Your
mode, volume and sensitivity are remembered.

### Sensitivity

The bars show how loud the microphone is right now. The white line is how loud a
slap has to be. The slider below moves the line.

- **Normal noise sets it off:** drag towards "Only hard slaps", until everyday
  noise stays left of the line.
- **Slaps are missed:** drag towards "Light taps count", until your slaps pass
  the line.

A sound also has to be at least twice as loud as the moment before it, so steady
noise such as music or a fan doesn't count.

### Ignoring its own clips

The microphone hears the clips too, so slaps are ignored while one is playing.
With headphones you can turn that off and slap faster.

### Command line

The app also runs without a window and takes flags for every setting. See
[COMMANDS.md](COMMANDS.md).

## Privacy

Spank measures how loud the microphone is and nothing else. It doesn't record or
save audio, and it never connects to the internet.

## Troubleshooting

**The bars don't move.** Check the default input device in Windows sound
settings. Then check that desktop apps may use the microphone, under
Settings > Privacy & security > Microphone.

**The bars move but slaps aren't counted.** Drag the slider towards "Light taps
count". If that isn't enough, turn off noise suppression for the microphone in
Windows or your sound driver, since it can filter out slaps.

**Slaps are counted but nothing plays.** Raise the volume in the app and click
**Play a sample**. Then check the default output device and restart the app.

**It stopped after I changed microphones.** Click **Start listening** again to
use the new one.

## Update or uninstall

To update, replace spank.exe with the one from the latest release.

To remove a downloaded copy, delete spank.exe. Its settings are in
`%APPDATA%\fyne\io.github.mithun-srinivasan.spank`, which you can delete too.

If you installed with build.bat, use the **Uninstall Spank** button at the bottom
of the window. It removes the app, its shortcuts and its settings.

## Build from source

You need [Go](https://go.dev/dl/) 1.22+ and 64-bit
[MinGW-w64](https://github.com/brechtsanders/winlibs_mingw/releases/latest).

```bat
git clone https://github.com/mithun-srinivasan/spank-for-windows.git
cd spank-for-windows
build.bat --build-only
```

Run `build.bat` without the option to also install the app and create shortcuts.
[CONTRIBUTING.md](CONTRIBUTING.md) covers how the code works, testing and
releasing. [CHANGELOG.md](CHANGELOG.md) lists what changed in each version.

## Credits and license

- Original project: [taigrr/spank][upstream]
- Windows version: spank-for-windows contributors
- Vibecoded with Claude assistance. Thanks to Anthropic and Claude for helping
  accelerate iteration.

Released under the [MIT License](LICENSE). This is an independent derivative and
is not affiliated with the original project's maintainers.

[badge-release]: https://img.shields.io/github/v/release/mithun-srinivasan/spank-for-windows?label=release
[badge-license]: https://img.shields.io/github/license/mithun-srinivasan/spank-for-windows
[badge-go]: https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go
[releases-latest]: https://github.com/mithun-srinivasan/spank-for-windows/releases/latest
[upstream]: https://github.com/taigrr/spank
