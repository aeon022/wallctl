# wallctl

Video wallpapers and a video screen saver for macOS, set up from the terminal.

![wallctl in the terminal](docs/tui.png)

- Add folders (local, iCloud Drive, Dropbox …) and every video in them is ready to pick
- One video for the desktop, one for the screen saver, or a random one every day
- No app window, no menu bar icon, no account, no network access
- Pauses when the desktop is covered or the display sleeps
- Sets a still frame as the macOS wallpaper, so lock screen and Settings match

## Install

You need Go and the Xcode command line tools (`xcode-select --install`).
wallctl is built on your Mac, so there is nothing to notarise or trust from a download.
Tested on macOS 27 (Apple silicon).

    git clone https://github.com/aeon022/wallctl.git
    cd wallctl
    make install

`make install` puts `wallctl` into `~/.local/bin` (make sure that is on your `PATH`), starts a
small background player at login and installs the screen saver. Pick the saver once in
System Settings → Wallpaper → Screen Saver → Wallctl.

    wallctl            # open the picker, quit any time with q
    make uninstall     # removes everything and brings back your old wallpaper

## Keys

| Key | |
|---|---|
| `a` | add a folder (Enter opens it or takes it, Space takes the highlighted one) |
| `x` | remove a folder from the list (files stay) |
| `Tab` | switch between wallpaper and screen saver |
| `Enter` | use this video |
| `r` / `o` | random every day / off |

## Good to know

- Formats: mp4, mov, m4v. No sound, the same video on every display.
- The selected videos are copied to `~/.config/wallctl/current` (an APFS clone for local files,
  so no extra space), which keeps them playing when a cloud drive is offline.
- macOS asks for permission the first time wallctl reads a cloud folder. After rebuilding it
  may ask again.
- Your videos are only read, never changed.

## Support

wallctl is free and MIT-licensed. If you like it: [support wallctl](https://buy.polar.sh/polar_cl_QAkyOCBT8fWjH9Q1NM7lmt99YlUF5TCOY7wnV3ijCHn) (pay what you want).

MIT License. Part of the same terminal toolbox family as
[missionctl](https://github.com/aeon022/missionctl).
