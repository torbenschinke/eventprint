# eventprint

A photo printer for the home and a photo booth for parties.

eventprint runs on a Raspberry Pi with a touchscreen and a Citizen CZ-01 (10 × 15 cm, dye
sublimation). After power-on it is a **home printer** that works like a tablet. For a party it
switches into the **kiosk**, where guests use it until the next power-on.

The UI is drawn by [gift](https://github.com/worldiety/gift) directly on the GPU, without a
browser. Its frame is gift's kiosk (package `kiosk`): status bar, Control Center, home screen,
dock and settings, laid out like iPadOS. The box speaks German and English, the frame and
eventprint's own screens alike. Printer setup is documented in [DRUCKER.md](DRUCKER.md)
(German).

## Features

### Home mode

- **Frame:** status bar with time, paper, upload service and network; Control Center pulled
  down from the top (Wi-Fi, dark mode, brightness, start a party); a dock with Fotos, Drucken,
  Aufträge and Einstellungen.
- **Home screen** with the inbox, printer status, a QR code for sending from a phone, and the
  entry into the kiosk. Photos from a phone (several at once) and from the camera land in the
  inbox and are **not** printed automatically.
- **Library (Fotos):** inbox, all photos, favourites, printed photos and past parties, in
  justified rows that keep each photo's aspect ratio, with multiple selection.
- **Sources:** a NAS over SMB (such as a Synology DiskStation) and USB sticks.
- **Print studio** with a true preview from the printer's own renderer; all formats share the
  one 10 × 15 paper:

  | Group  | Options |
  |--------|---------|
  | Format | single, square, two photos, photo strip, passport photos at real size (35 × 45 mm), collage |
  | Design | borderless, passe-partout (5 mm, 7.5 mm or 1 cm), Polaroid, film, gallery; frame in white, cream or black |
  | Image  | colour look (original, black and white, warm, cool, vintage), crop on faces |
  | Text   | caption in the Polaroid strip, three fonts, date stamp |
  | Print  | number of copies, glossy or matte finish |

- **Jobs (Aufträge)** with printer state, retry, cancel, resume after a paper change, and a
  paper counter the device keeps itself.
- **Sharing** of a party, a selection or everything to a USB stick; **HEIC** from iPhones if
  libheif is installed.

### Kiosk (party) mode

- A dark screen in the party's colour with a QR code and the photos of this party only, in
  the kiosk's guided access: no dock, no settings, no library.
- Tap a photo, choose a layout (full frame, passe-partout, Polaroid) and up to the configured
  number of copies, print. Photos from phones and the camera are printed at once, depending on
  the settings; by default a camera capture is printed as a Polaroid.
- If the automatic Polaroid crop finds more faces than fit the Polaroid window, the sheet
  becomes a passe-partout with a 1 cm border instead of cutting faces off; the preview shows it.
- The Control Center offers only **Betreuung** (operator) and **Feier beenden** (end party),
  both behind the operator PIN. Betreuung resumes the printer, reports paper and copies photos
  to USB without ending the party. Otherwise the kiosk ends at the next power-on.

## Quick start on a desktop

Without a printer (test mode) and without OpenCV:

```bash
go run -tags nofacecrop ./cmd/gift-app -window                # 1280 × 720
go run -tags nofacecrop ./cmd/gift-app -window -size 800x480  # another size
```

Data goes to `~/.local/share/eventprint`; images placed in its `camera/` subdirectory arrive as
if a camera took them. `-tags giftauto` also enables gift's automation interface on
`127.0.0.1:7391` (screenshots, input); never build the device with it.

## Build and verify

```bash
./scripts/build.sh
```

The full loop, in a fixed order:

```
go build  ->  go vet  ->  go test | speclink evidence  ->  speclink verify  ->  speclink generate
```

Evidence comes **before** verification because `speclink verify` needs to know which tests ran
in this run (hence also `go test -count=1`). Binaries end up in `dist/`, the derived
specification in [SPECIFICATION.md](SPECIFICATION.md); speclink is installed into `.tools/bin`
in the version `go.mod` names. `gift-app` needs cgo and OpenCV, `photoupld` does not, so for a
foreign architecture `gift-app` is skipped rather than built into a binary that would not start.

| Variable       | Effect |
|----------------|--------|
| `FACECROP=0`   | build without face detection, i.e. without OpenCV and gocv |
| `SKIP_TESTS=1` | build only; no specification is generated |
| `TARGETS`      | space-separated `os/arch` list, e.g. `"linux/arm64 linux/amd64"` |

### Requirements and speclink

Requirements are Go source in `requirements/` (functional ones in `requirements/fun/`,
decisions in `requirements/dec/`), their source documents in `requirements/_sources/`. Every
use case names its requirement in a `*.annotation.go` file beside it, and every test ends with
`spec.Verified(t, …)`. `speclink.json` selects the profile `go_nago_ddd1`. Four measures must
all reach 100 %, or the build fails:

| Measure   | Question |
|-----------|----------|
| accounted | Has every segment of the source documents become a requirement? |
| bound     | Does every use case name a requirement? |
| covered   | Is every requirement implemented by a use case? |
| verified  | Has a test shown that the code does what the requirement asks? |

`speclink.lock` belongs in the repository: it records which test verified which requirement,
when, and in which wording. When a requirement is reworded, its evidence expires.

## Installation on a Raspberry Pi

The box is installed and kept up to date by the
[kiosk installer of gift](https://gift.dev/docs/concepts/kiosks/#installation-and-updates)
(`cmd/kiosk-installer`). On a fresh Raspberry Pi OS (Debian 13):

```bash
sudo apt install golang-go
sudo go run github.com/worldiety/gift/cmd/kiosk-installer@latest github.com/torbenschinke/eventprint/cmd/gift-app install
```

The installer reads [`cmd/gift-app/install.yml`](cmd/gift-app/install.yml): it installs the
packages listed there, clones the repository, builds `gift-app`, runs
[`deploy/setup.sh`](deploy/setup.sh), makes eventprint the kiosk of the box in place of the
desktop, and restarts. `deploy/setup.sh` adds the data directory, the TV mirroring script,
camera rules, a persistent journal, and the CUPS queue once a printer is on USB.

| Path or unit | Content |
|---|---|
| `/usr/local/bin/eventprint` | the program |
| `/var/lib/eventprint` | data: photos, print jobs, archive of originals, settings |
| `/run/eventprint` | kiosk state; survives a program restart, not a reboot |
| `/etc/default/eventprint` | settings of this box, editable by hand |
| `/usr/local/bin/eventprint-displays` | TV mirroring, from `deploy/displays.sh` |
| `/var/lib/gift-kiosk-installer/src` | the box's checkout of the repository |
| `/etc/gift-kiosk-installer/installer.yml` | the package and branch the box follows |
| `eventprint-kiosk.service` | the kiosk session: labwc with eventprint, as root on tty1 |
| `gift-kiosk-installer.service` | fetches and builds the current revision at every start |

What concerns only this box (printer queue, upload token, NAS) goes into
`/etc/default/eventprint` as `KEY=value` lines; the kiosk's launcher reads it at every start of
eventprint, over the `env` of `install.yml`. `deploy/setup.sh` creates the file with all keys
commented out and adds `EVENTPRINT_PRINTER` once the printer queue exists.

```bash
sudo gift-kiosk-installer status            # what is installed
sudo gift-kiosk-installer update -restart   # update now over SSH, without a reboot
sudo gift-kiosk-installer uninstall         # turn the box back into a desktop
```

- **Boxes set up with the former `scripts/install.sh`** are converted by the same command:
  `deploy/setup.sh` removes the old units and restores the previous lightdm configuration;
  the data and `/etc/default/eventprint` stay.
- **Face detection** needs OpenCV, which gocv compiles against; Debian 13's version is older
  than the one gocv is written for. If the build fails on it, set `build: {tags: [nofacecrop]}`
  in `install.yml`. The box then always crops centred, as detection does when it finds no face.

### First start

gift's kiosk first asks for the language (Deutsch or English). It can be changed later under
**Settings → General → Language** and applies at once to every screen of the box, to the
messages of the printer and the upload service, and to the on-screen keyboard. The question
comes again only after a factory reset. The texts are resources of
[github.com/worldiety/i18n](https://github.com/worldiety/i18n) under keys that begin with
`eventprint.`, next to the screens in `app/device/ui/text_*.go` and in a `text.go` per domain
package.

### Updates

At every start the box shows its background while `gift-kiosk-installer.service` fetches
`origin/master`, with a status line such as "Checking for updates …" in the device language.
If nothing changed, eventprint starts at once; otherwise the installer resets the checkout with
`git reset --hard`, builds, runs `deploy/setup.sh` as root and starts the new revision. The
boot splash shows the same background and is already rotated like the kiosk's screen.

- **eventprint always starts.** No network at a party is normal: a failed update leaves the
  installed revision in place, and the next start tries again.
- **A runnable binary always remains.** The new build happens next to the running one and is
  swapped in only on success.
- **Nothing is tested at boot**; that is what `scripts/build.sh` is for.

**Shipping a change** means pushing to `master` and restarting the box. System configuration
ships the same way, through `deploy/setup.sh` (udev rules, journal settings, the masked volume
monitor) and `install.yml` (packages); the script runs after every new revision and must be
idempotent. **The accepted price:** whoever can push to `master` runs commands as root on the
box. To roll back: `git revert`, push, power-cycle.

**Operating system updates** are under **Settings → General → Software Update**, in two kinds,
each behind a warning that it may make the system incompatible with eventprint: *System
Packages* (`apt upgrade`) and *Distribution Upgrade* (`apt dist-upgrade`). The page also offers
*Restart and Update* for eventprint itself.

## Settings

Everything can be set up on the device under **Settings**; tokens and credentials are easier to
put into `/etc/default/eventprint`.

| Page | From | Content |
|---|---|---|
| Wi-Fi, Ethernet | gift | networks, IP configuration |
| General | gift | About, Software Update, Storage, Date & Time, Language, Startup, restart, shut down, Reset to Factory Settings |
| Display | gift | appearance, glass, Reduce Transparency, brightness, rotation, scale |
| Passcode | gift | an optional code for the settings |
| **Drucker & Papier** (printer, paper) | eventprint | CUPS queue or test mode, print speed, crop on faces, paper stock |
| **Handy-Upload** (phone upload) | eventprint | pairing with the upload service, manual token |
| **Konten & Quellen** (sources) | eventprint | NAS |
| **Kiosk-Modus** (kiosk mode) | eventprint | party title and colour, instant printing, guest layouts, copy limit, operator PIN |
| **Speicher & USB** (storage, USB) | eventprint | storage use, copy to USB, delete all photos |

### Environment variables

Defaults for a fresh device; they apply only while the settings hold no value:

| Variable | Meaning |
|---|---|
| `EVENTPRINT_PRINTER` | CUPS queue, e.g. `CZ01`; empty means test mode |
| `EVENTPRINT_RELAY_URL` | base URL of the upload service `photoupld` |
| `EVENTPRINT_RELAY_TOKEN` | the box's access token at the upload service |
| `EVENTPRINT_NAS_HOST` | NAS name or address, also `smb://diskstation/photo` |
| `EVENTPRINT_NAS_USER`, `EVENTPRINT_NAS_PASSWORD` | NAS login |
| `EVENTPRINT_NAS_SHARE` | NAS share, e.g. `photo` |

Operation and diagnostics:

| Variable | Meaning |
|---|---|
| `EVENTPRINT_DATA_DIR` | data directory; else `STATE_DIRECTORY`, else `~/.local/share/eventprint`. `install.yml` sets `/var/lib/eventprint` |
| `EVENTPRINT_RUNTIME_DIR` | kiosk state; else `RUNTIME_DIRECTORY`, else a temp directory. `install.yml` sets `/run/eventprint` |
| `EVENTPRINT_CAMERA_DIR` | tethering directory, default `<data>/camera`; `off` disables the camera |
| `EVENTPRINT_PRIMARY_OUTPUT` | touchscreen output for `eventprint-displays` if its choice is wrong, e.g. `HDMI-1`; default the first DSI output |
| `EVENTPRINT_DISPLAY_POLL` | seconds between checks for new screens in `eventprint-displays`, default 5 |
| `EVENTPRINT_IDLE_TPS` | tick rate while idle, default 30 |
| `EVENTPRINT_DRAW_ALWAYS` | if set, redraw every frame instead of only on change |
| `EVENTPRINT_NO_DIRECT` | if set, draw through an intermediate buffer instead of directly to the screen |
| `EVENTPRINT_TEST_OUTPUT` | tests only: directory for the rendered layouts |

### Printer

**Drucker & Papier** offers the queues from `lpstat -a`. Until one is chosen the device runs in
test mode: jobs go through everything including rendering, and the result is discarded. After
loading a new paper set, tap **Neues Set eingelegt**.

`deploy/setup.sh` creates the CUPS queue `CZ01` itself: `lpinfo` provides the USB device URI,
which selects the Gutenprint PPD. The queue gets `printer-error-policy=abort-job`, so CUPS never
repeats a failed job on its own and prints a picture twice. If the script finds no printer or
more than one, it sets up **nothing** and says so.

### Phone upload

`photoupld` is a small Nago service on the internet; the box stays unreachable from outside and
polls it. **Set up the service** (once, by the operator):

1. Run `go run ./cmd/photoupld` on the public server. HEIC needs libheif there too
   (`sudo apt install libheif1`); the log says so at start if it is missing.
2. On a server without users, photoupld enables Nago's bootstrap administrator
   `admin@localhost` for one hour (password in `cmd/photoupld/main.go`). Sign in and enter the
   public base URL under **Einstellungen → Foto-Upload**.
3. Configure a mail server (SMTP) in the admin center; pairing codes are sent through it.

**Pair a box** (any registered user, any number of boxes):

1. On the box, open **Handy-Upload**, enter the service address and your e-mail address, tap
   **Code per Mail anfordern**.
2. Enter the six-digit code from the mail; it is valid for 30 minutes and used up after five
   wrong attempts.
3. Service and box exchange the access token themselves (role **Fotobox-Relay**, named
   "Fotobox „…“" after the party title, deletable in the admin center), and the user gets a
   mail that a box was paired.

Under **Meine Fotoboxen** (role **Fotobox-Besitzer**, given at the first pairing) users see
and unpair their boxes, for example before lending one. Only registered, confirmed and unlocked
users get a code; the box never learns whether an account exists. A manually created token
still works via **Token von Hand eintragen** or the `EVENTPRINT_RELAY_*` variables.

In home mode the QR code carries `m=inbox`: the upload page asks for no layout and puts several
pictures into the inbox. In the kiosk it asks for the layout and the picture is printed at once.

### NAS (Synology and other SMB shares)

In **Konten & Quellen** enter the address (`diskstation.local` or an IP address), user and
password, tap **Anmelden und Freigaben suchen** and choose the share (on Synology usually
`photo` or `home`). The photos then appear under **Fotos → NAS** and behind the **NAS** icon.

- The box speaks SMB 2/3 itself (pure Go, `go-smb2`): it mounts nothing, needs no root or
  polkit rule for it, and only reads. SMB1 is not supported (DSM 7 disables it anyway).
- Thumbnails come from `@eaDir`, which Synology Photos and File Station create; without them
  the gallery loads the originals, noticeably slower.
- The password is stored in the settings on the SD card; best use a NAS user that may only read
  the photo folders.

### Screens

gift's kiosk picks the density from the panel's pixels per inch: one point per 1/132 inch, as
on an iPad, rounded to a quarter, so a 44-point control is a little over 8 mm tall on any panel.
A 10-inch panel with 1920 × 1200 pixels gets 175 %, an area of 1097 × 686 points.
**Settings → Display → Scale** goes up to two quarter steps larger or smaller, like macOS's
"Larger Text … More Space". Tested at 800 × 480, 1024 × 600, 1280 × 720, 1920 × 1200 and
Full HD.

- **Layout:** below 1000 × 600 points the layout is compact: narrower columns, shorter texts,
  settings as list and detail like on an iPhone; dialogs scroll, their buttons stay. The log
  reports it at start (`display viewport=… compact=…`). Text sizes and buttons (prominent,
  tinted, plain; heights by control size) follow gift.
- **Rotation:** the box is landscape. A panel built upright, like the Touch Display 2, is
  turned at installation (`orientation: landscape` in `install.yml`). If the picture is upside
  down, turn it under **Settings → Display**; the kiosk remembers it, and touch turns along.
- **Session:** labwc (Wayland) runs as root on the first terminal with eventprint as the only
  program and the background from `cmd/gift-app/img` behind it; its `rc.xml` has no key
  bindings, since a Raspberry Pi 400 is itself a keyboard. Not X11: on the Pi 5 it tears while
  scrolling, because the GPU renders but the DSI panel hangs off the RP1.
- **TV mirroring:** `eventprint-displays` mirrors a TV onto the panel, also one connected
  later. wlroots has no clone mode like `xrandr --same-as`, so the TV is placed at the panel's
  position and scaled to show the same area.
- **Touch polling:** the Touch Display 2 is polled at roughly 40 Hz out of the box, which made
  dragging judder; gift's kiosk sets 4 ms with a udev rule.

### Performance and image formats

- Camera photos are decoded with libjpeg-turbo (`libturbojpeg0`, loaded at runtime, no cgo),
  scaled down while decoding for thumbnails. Without it Go's `image/jpeg` is used, much slower;
  the log says so at start.
- The print preview works on originals scaled to 1600 pixels and keeps them with the detected
  faces while you design; printing uses the full resolution.
- The UI draws only when something changes (gift `DrawOnDemand`): idle, a few frames per minute
  instead of 60 per second, and the Pi stays cool.
- HEIC: `pkg/heif` loads libheif at runtime (purego, no cgo); without it only JPEG and PNG are
  accepted. The format is patent-encumbered; the operator is responsible for whether using the
  installed codec is permitted.

## Camera

The box detects USB/PTP cameras with `gphoto2`; the automatic Polaroid crop uses GoCV with
OpenCV 4.x and the embedded YuNet model. `install.yml` installs both; for a manual build
(cgo, and an OpenCV that `pkg-config --modversion opencv4` finds):

```bash
sudo apt install gphoto2 libopencv-dev pkg-config
```

The camera can be plugged in or out at any time; within ten seconds tethering starts. On
release `gphoto2` downloads the capture and leaves the original on the memory card; the device
takes it into the inbox (home mode) or the party (kiosk) and, depending on the settings,
straight to the printer. The kiosk shows whether the camera is ready.

- The ten seconds apply only to the **search** while no camera is on USB. A **running**
  session that drops is re-established at once, and captures taken meanwhile are fetched with
  `--get-all-files --new`, because `--capture-tethered` only downloads new ones.
- Instant printing and the guests' default layout are in **Kiosk-Modus**; the face-based crop
  (on by default) can be switched off in **Drucker & Papier**. Without faces it is centred.
- A file is removed only after a successful import and, where applicable, a queued print job.
  It counts as complete only when it ends with its end marker (JPEG `FFD9`, PNG `IEND`).
  Failed print jobs are retried at growing intervals.

### When captures go missing

`deploy/setup.sh` handles two known causes:

- The **GVFS volume monitor** grabs every PTP camera and holds it; `gphoto2` then reports
  `Could not claim the USB device` or loses the device. The monitor is masked, and its D-Bus
  activation is disabled via `/usr/local/share`, since D-Bus would otherwise start it again.
- **USB autosuspend** puts devices to sleep after two seconds idle; a tethered camera waiting
  for the shutter counts as idle, and the PTP session breaks. A udev rule keeps cameras awake.

A third cause needs a hand: the Sony A7 III charges over USB while **Menu → Setup → USB Power
Supply** is on. On a Raspberry Pi 400 all ports share one current limit; the kernel logged
hundreds of `over-current` episodes starting at the camera's port, taking printer, touchscreen
and keyboard down. Set it to **Off**, and if that is not enough, use a powered USB hub.

To check: `gphoto2 --auto-detect` lists the camera, and `journalctl -t eventprint -f` shows
`camera connected` or `camera tethering dropped`.

## Photos: sharing and deleting

Every picture is kept unchanged under `/var/lib/eventprint/photos/originals/`, with its EXIF
block and original compression (HEIC stays HEIC). Printing, display and sharing use this file.

- **Copy to USB:** plug in a stick, open **Speicher & USB**, choose the party, copy, eject (in
  the kiosk: through Betreuung). Photos land in `eventprint/<date> <party>/` named
  `<capture time>_<original name>`; a repeated copy skips files already there. The stick is
  mounted through udisks; eventprint runs as root and needs no polkit rule.
- **Delete all photos** (**Speicher & USB → Box verleihen → Alle Bilder löschen**), for lending
  the box: deletes all photos with originals, thumbnails, leftover camera files and finished
  print jobs, but keeps Wi-Fi, the upload service, the printer and the other settings. While
  jobs are still printing it deletes nothing.
- **Reset to Factory Settings** (**Settings → General**, from gift) empties the app's data
  directory, including photos, settings and PIN, and restarts. Known networks and
  `/etc/default/eventprint` stay.

## Operator PIN

There is **no** PIN out of the box. Set a six-digit PIN under **Kiosk-Modus** before the box
goes to a party; the pre-flight check at kiosk start warns if it is missing. Without a PIN only
a restart ends the kiosk. The PIN is stored as an Argon2 derivation. After three wrong attempts
input is blocked for a growing time, capped at 15 minutes; an unlock expires after ten minutes.

## Print quality

Gutenprint's PPD declares for 4x6 an image area of **1266 × 1836 pixels at 300 dpi**, including
the borderless bleed around the visible 1200 × 1800 pixels. The application builds this CUPS
raster itself and validates the JPEG, the PPD, the raster header, the file length and all three
1408 × 1836 printer planes before passing the stream raw to CUPS; a wrong size never reaches
the printer. Frames and the Polaroid layout are computed on the visible area, full bleed covers
the whole raster. The measured tone curve is applied before rasterising, exactly once.

The CZ-01 supports only 300 × 300 dpi; Gutenprint offers 300 × 600 dpi for the related CW-02,
CX-02 and DNP DS620, but a single entry for the CZ-01:

```bash
/usr/lib/cups/driver/gutenprint.5.3 cat gutenprint.5.3://citizen-cz-01/expert | grep "^\*Resolution "
```

- `StpImageType=Photo` is set: photo colour processing instead of the default `TextGraphics`.
- `StpColorPrecision=Best` has **no effect**: the PPD sets `cupsBitsPerColor 8` for both
  levels, `Best` only adds the hint `cupsPreferredBitsPerColor 16`, and the sources are 8-bit
  JPEGs anyway.
- `StpPrintSpeed` defaults to **`LowSpeed`**: at normal speed the head dwells less on each line
  and prints look washed out. Change it under **Drucker & Papier → Geschwindigkeit**.
- The rendered JPEG is compressed once, at quality 95, and gets a JFIF segment, without which
  CUPS does not recognise the type (see [DRUCKER.md](DRUCKER.md)).

## Troubleshooting

### Nothing prints

The jobs screen shows the printer state (queue not set up, printer stopped, queue not
accepting, the device's message such as "Out of paper") and per job the CUPS job ID (e.g.
`CZ01-12`), the IPP reason on failure (e.g. `canceled-at-device`) and CUPS's plain-text cause.
A job counts as done only when CUPS confirms `job-completed-successfully` in
`lpstat -l -W completed`, not when `lp` accepts it; CUPS can still drop a job silently after
that.

```bash
lpstat -l -W completed -o CZ01     # outcome of the last jobs
lpstat -p CZ01                     # printer state
sudo cupsenable CZ01               # resume a stopped printer
```

### The printer stopped

When paper or ribbon runs out or USB drops, the Gutenprint backend exits with status 4 ("stop
printer") and CUPS **stops the queue**. The device resumes it itself, first after 15 seconds,
then at growing intervals. Right after a paper change, tap **Eingelegt – weiter drucken** in
the print dialog or **Drucker freigeben** under Aufträge. No sheet is printed twice.

### Black screen and logs

The background appears right after power-on; eventprint follows once
`gift-kiosk-installer.service` has fetched and, if new, built the revision: a few seconds
without network, a few minutes after a push. If it does not:

```bash
sudo gift-kiosk-installer status
journalctl -b -t eventprint                  # the program
journalctl -b -u gift-kiosk-installer        # the update at start
journalctl -b -u eventprint-kiosk            # the kiosk session
journalctl -b -t eventprint-kiosk-display    # TV mirroring
```

Raspberry Pi OS keeps the journal in RAM (`40-rpi-volatile-storage.conf`), so an event's logs
were lost before anyone read them. `deploy/setup.sh` installs `99-eventprint-persistent.conf`
(persistent, at most 500 MB); the `99` matters, a `10` would lose against the distribution's
`40`.

## Architecture

The layout is the one speclink checks under the profile `go_nago_ddd1`: domain logic under
`app/<context>/`, one use case per file, wiring in exactly one place. The domain uses Nago's
small base types (`permission.Auditable`, `data.Repository`) but no Nago web server.

```
app/device/          mode, settings, PIN, roles, intake of incoming pictures
app/device/cfg/      wiring of all contexts (the only place that picks adapters)
app/device/ui/       UI with gift (home mode and kiosk)
app/photo/           photos: import, library, inbox, parties, originals
app/printing/        layout, renderer, print jobs, CUPS
app/relay/           box side of the upload service
app/camera/          tethering with gphoto2
app/nas/             NAS over SMB: shares, folders, thumbnails, import
app/usb/             USB sticks: detect, copy, eject, read
app/wifi/            Wi-Fi through NetworkManager
app/upld/            upload service: sessions, queues
app/pairing/         upload service: pairing boxes by mail and one-time code
app/photoupld/       upload service: wiring and the page for phones
pkg/xgift/           generic gift building blocks, meant for upstream
pkg/heif/            HEIF through libheif via purego
pkg/orient/          EXIF orientation
pkg/facecrop/        face detection (OpenCV)
pkg/diskfree/        free space on a volume
pkg/permtext/        translatable texts of permissions
cmd/gift-app/        the device
cmd/photoupld/       the upload service on the internet
deploy/              setup.sh and displays.sh for the box
requirements/        requirements and their source documents
```

Decisions that may surprise:

- **No user accounts.** The role follows from the mode: owner in home mode, guest in the kiosk,
  operator after the PIN. Every use case checks its permission against that role, so guests not
  seeing the library is enforced by the use cases, not the UI: even a private photo whose ID a
  guest knows stays hidden.
- **The kiosk state lives in `/run/eventprint`.** A program restart (crash) finds it again, a
  device restart does not; that is the way back to home mode.
- **One renderer for everything.** The three kiosk layouts are combinations of the general
  layout, and the preview comes from the same renderer as the print.
- **One job per sheet.** A paper change in the middle of a batch repeats only the missing sheet.
- **Printing uses the original**, rotated upright only while rendering; the file stays what the
  camera or phone delivered.
- **The UI is the session.** If eventprint ends, systemd restarts the whole kiosk session.

## Tests

```bash
go test -tags nofacecrop ./...
EVENTPRINT_TEST_OUTPUT=/tmp/tpl go test ./app/printing/   # also writes the rendered layouts
```

- **Domain:** every use case with its permissions, against faked commands (`lpstat`, `lsblk`,
  `udisksctl`, `nmcli`) and a simulated upload service.
- **Renderer:** at the pixel level: paper geometry, even passe-partout border, passport photos
  at real size, filters, captions, date stamp, the fallback from Polaroid to passe-partout.
- **UI:** with `gifttest`, gift's test harness, without window or GPU: home mode after start,
  kiosk start, guests see only the party, operator and party end through the Control Center
  with PIN, settings on the device (`app/device/ui/ui_test.go`).

## Screenshots

Taken on a Raspberry Pi 5 with a 10-inch panel of 1920 × 1200 pixels: the setup at the first start, then home
screen, library and print studio in home mode, in light and dark appearance, and at a scale of 200 %, where the
screen is 960 × 600 points and the layout is the compact one of a 7-inch panel.

![Setup at the first start: the choice of the language](docs/screenshots/setup.jpg)

|         | Home screen | Library | Print studio |
|---------|-------------|---------|--------------|
| Light   | ![Home screen, light](docs/screenshots/light-home.jpg) | ![Library, light](docs/screenshots/light-library.jpg) | ![Print studio, light](docs/screenshots/light-studio.jpg) |
| Dark    | ![Home screen, dark](docs/screenshots/dark-home.jpg) | ![Library, dark](docs/screenshots/dark-library.jpg) | ![Print studio, dark](docs/screenshots/dark-studio.jpg) |
| Compact | ![Home screen, compact](docs/screenshots/compact-home.jpg) | ![Library, compact](docs/screenshots/compact-library.jpg) | ![Print studio, compact](docs/screenshots/compact-studio.jpg) |
