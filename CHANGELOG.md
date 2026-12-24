# Changelog

## 1.2.0 - 2026-12-24

### Added

- Volume control and a **Play a sample** button.
- **Reset count** button.
- The count jumps when a slap lands, unless animations are turned off.
- `-volume` flag.
- Contributor guide and this changelog.

### Changed

- New window layout, with the meter and its slider together. The slider now
  moves the same way as the white line.
- The sensitivity range reaches much lighter taps, and the default is more
  sensitive. A threshold saved by 1.1.0 is kept, but the same `-sensitivity`
  number now means a lighter tap at every level except 1.
- New square icon that is readable at small sizes.
- Listening with the window open uses well under half the processor time it did.

## 1.1.0 - 2026-12-24

### Added

- Redesigned window with a live microphone meter.
- Mode and sensitivity are remembered.
- `-ignore-own-sound` and `-version` flags.

### Fixed

- Microphones that aren't stereo are read correctly.
- The app no longer triggers itself with its own clips.
- Microphone problems are explained instead of hidden.
- Command-line output appears in the terminal.
- Uninstall removes the app properly.
- `build.bat` finds a 64-bit GCC and no longer downloads the audio again.

## 1.0.2 - 2026-03-22

Last of the original releases, following 1.0.0 and 1.0.1 on the same day.
