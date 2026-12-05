#!/usr/bin/env bash
#
# Richtet die Box für eventprint ein. Der kiosk-installer von gift führt es
# als post_script aus (siehe cmd/gift-app/install.yml): bei der Installation
# und nach jedem Update auf eine neue Revision, als root. Es ist wiederholbar
# und ändert nichts, was schon stimmt.
#
# Was hier nicht mehr steht, weil gift es übernimmt: die Pakete
# (install.yml), das Bauen, die Kiosk-Sitzung unter labwc anstelle des
# Desktops, das Aktualisieren bei jedem Start und die Touch-Abfrage alle
# 4 ms. eventprint läuft als root, polkit-Freigaben für NetworkManager und
# udisks braucht es deshalb nicht mehr.
#
# ACHTUNG: Wer auf den Zweig pushen kann, dem die Box folgt, führt hier
# Befehle als root aus.

set -uo pipefail

readonly ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

log() { printf 'eventprint-setup: %s\n' "$*"; }

# install_if_changed kopiert eine Datei nur, wenn sie sich unterscheidet.
install_if_changed() {
  local mode="$1" src="$2" dst="$3"
  if ! cmp -s "${src}" "${dst}"; then
    log "${dst} angleichen"
    install -D -m "${mode}" "${src}" "${dst}"
  fi
}

# write_if_changed schreibt den Inhalt von stdin, wenn er sich unterscheidet,
# und gibt dann 0 zurück.
write_if_changed() {
  local dst="$1" want
  want="$(cat)"
  if [[ "$(cat "${dst}" 2>/dev/null)" == "${want}" ]]; then
    return 1
  fi
  log "${dst} schreiben"
  mkdir -p "$(dirname "${dst}")"
  printf '%s\n' "${want}" >"${dst}"
}

# ------------------------------------------------------------------- Daten ---
# Fotos, Aufträge, Archiv und Einstellungen; install.yml setzt
# EVENTPRINT_DATA_DIR hierher. Auf einer umgestellten Box liegen sie schon da.
install -d -m 0750 /var/lib/eventprint

# ----------------------------------------------------------------- Anzeige ---
# Dreht ein hochkant gebautes Panel ins Querformat und spiegelt einen
# Fernseher. Läuft in der Sitzung neben eventprint (install.yml: session).
install_if_changed 0755 "${ROOT_DIR}/deploy/displays.sh" /usr/local/bin/eventprint-displays

# Die Einstellungen dieser Box. Der Launcher liest die Datei bei jedem Start;
# hier wird sie nur angelegt, wenn es sie noch nicht gibt.
if [[ ! -e /etc/default/eventprint ]]; then
  log "/etc/default/eventprint anlegen"
  cat >/etc/default/eventprint <<'EOF'
# Einstellungen dieser Box, die nicht ins Repository gehören. Wird bei
# jedem Start von eventprint gelesen; nach einer Änderung neu starten.
#
# Vorgaben für ein frisch eingerichtetes Gerät; sie gelten nur, solange in
# den Einstellungen nichts steht:
#EVENTPRINT_PRINTER=CZ01
#EVENTPRINT_RELAY_URL=https://…
#EVENTPRINT_RELAY_TOKEN=…
#EVENTPRINT_NAS_HOST=smb://nas/photo
#EVENTPRINT_NAS_USER=…
#EVENTPRINT_NAS_PASSWORD=…
#
# Anzeige, siehe README, Abschnitt Bildschirme:
#EVENTPRINT_ROTATE=left
#EVENTPRINT_UI_DENSITY=2
EOF
fi

# --------------------------------------------------- Umstellung alter Boxen ---
# Bis Dezember 2026 richtete scripts/install.sh die Box ein: eigene Units, ein
# Dienstnutzer, lightdm mit automatischer Anmeldung in eine labwc-Sitzung.
# Die Kiosk-Sitzung von gift tritt an ihre Stelle; die alten Units liefen
# sonst daneben und startete eventprint ein zweites Mal.
old_units=0
for unit in eventprint.service eventprint-update.service eventprint-provision.service; do
  if [[ -f "/etc/systemd/system/${unit}" ]]; then
    log "alte Unit ${unit} entfernen"
    systemctl disable --now "${unit}" >/dev/null 2>&1
    rm -f "/etc/systemd/system/${unit}"
    old_units=1
  fi
done
if [[ ${old_units} -eq 1 ]]; then
  systemctl daemon-reload
fi
rm -f /usr/local/bin/eventprint-kiosk-session /etc/udev/rules.d/72-eventprint-touch-poll.rules
# Der Desktop, den die Einstellungen wieder wählen können, soll der von
# Raspberry Pi OS sein und nicht die alte Kiosk-Anmeldung.
if [[ -f /etc/lightdm/lightdm.conf.vor-eventprint ]]; then
  log "lightdm.conf von vor eventprint zurückholen"
  mv -f /etc/lightdm/lightdm.conf.vor-eventprint /etc/lightdm/lightdm.conf
fi
rm -f /etc/lightdm/lightdm.conf.d/90-eventprint.conf

# ----------------------------------------------------------------- Journal ---
# Raspberry Pi OS hält das Journal im RAM. Auf einem Gerät ohne Fernzugang
# sind Logs, die einen Neustart nicht überleben, wertlos: Nach der ersten
# Veranstaltung war nicht mehr feststellbar, warum Aufnahmen fehlten. Die 99
# schlägt die 40 der Distribution.
if write_if_changed /etc/systemd/journald.conf.d/99-eventprint-persistent.conf <<'CONF'
# Von eventprint gesetzt, siehe deploy/setup.sh.
[Journal]
Storage=persistent
SystemMaxUse=500M
CONF
then
  systemctl restart systemd-journald && journalctl --flush
fi

# ------------------------------------------------------------------ Kamera ---
# Der Volume-Monitor von GVFS greift jede PTP-Kamera ab, sobald sie am Bus
# auftaucht, und gphoto2 kommt dann nicht mehr an sie heran.
for unit in gvfs-gphoto2-volume-monitor gphoto2-volume-monitor; do
  if [[ -e "/usr/libexec/${unit}" || -e "/usr/lib/gvfs/${unit}" ]]; then
    state="$(systemctl --global is-enabled "${unit}.service" 2>/dev/null || true)"
    if [[ "${state}" != *masked* ]]; then
      log "${unit} abschalten, damit gphoto2 an die Kamera kommt"
      systemctl --global mask "${unit}.service" >/dev/null 2>&1
    fi
  fi
done
# Der D-Bus-Dienst startet den Monitor auch ohne Unit; /usr/local/share geht
# /usr/share vor.
if [[ -f /usr/share/dbus-1/services/org.gtk.vfs.GPhoto2VolumeMonitor.service ]]; then
  write_if_changed /usr/local/share/dbus-1/services/org.gtk.vfs.GPhoto2VolumeMonitor.service <<'CONF' || true
[D-BUS Service]
Name=org.gtk.vfs.GPhoto2VolumeMonitor
Exec=/bin/false
CONF
fi
# Kameras gehören gphoto2, nicht udisks und nicht dem MTP-Abtaster, und sie
# schlafen am USB nicht ein: sonst bleibt eine Aufnahme auf der Karte liegen.
udev=0
write_if_changed /etc/udev/rules.d/70-eventprint-camera.rules <<'RULE' && udev=1
SUBSYSTEM=="usb", ENV{ID_GPHOTO2}=="1", MODE="0664", GROUP="plugdev", TAG+="uaccess", ENV{UDISKS_IGNORE}="1", ENV{MTP_NO_PROBE}="1"
SUBSYSTEM=="usb", ENV{ID_USB_INTERFACES}=="*:060101:*", MODE="0664", GROUP="plugdev", TAG+="uaccess", ENV{UDISKS_IGNORE}="1", ENV{MTP_NO_PROBE}="1"
RULE
write_if_changed /etc/udev/rules.d/71-eventprint-usb-nosuspend.rules <<'RULE' && udev=1
SUBSYSTEM=="usb", ENV{ID_GPHOTO2}=="1", TEST=="power/control", ATTR{power/control}="on"
SUBSYSTEM=="usb", ENV{ID_USB_INTERFACES}=="*:060101:*", TEST=="power/control", ATTR{power/control}="on"
RULE
if [[ ${udev} -eq 1 ]]; then
  udevadm control --reload-rules
fi

# ----------------------------------------------------------------- Drucker ---
# Die Warteschlange richtet sich selbst ein, sobald ein Drucker am USB hängt:
# lpinfo kennt das Gerät und die passende PPD. Ohne Drucker läuft die Box im
# Testbetrieb; die nächste neue Revision oder ein erneutes install versucht es
# wieder.
systemctl enable --now cups.service >/dev/null 2>&1

PRINT_QUEUE="CZ01"
# Das Papierformat, für das die Anwendung ihren Raster baut (10x15 cm). Fehlt
# es in der PPD, scheitert jeder Druck; siehe validateCZ01PPD in
# app/printing/cups_raster.go.
REQUIRED_PAGE_SIZE="w288h432"

# detect_printer_uri liefert das USB-Ziel des angeschlossenen Druckers, ohne
# Treiber als usb://CITIZEN%20SYSTEMS/CZ-01?serial=…, mit ihm als
# gutenprint53+usb://citizen-cz-01/….
detect_printer_uri() {
  lpinfo -v 2>/dev/null | awk '
    $1 == "direct" && ($2 ~ /^usb:\/\// || $2 ~ /^gutenprint[0-9]*\+usb:\/\//) { print $2 }
  '
}

# model_key liefert die Gutenprint-Kennung des Modells aus dem Geräte-URI.
model_key() {
  local uri="$1" rest model
  rest="${uri#*://}"
  if [[ "${uri}" == gutenprint*+usb://* ]]; then
    printf '%s' "${rest%%/*}"
    return 0
  fi
  model="${uri%%\?*}"
  model="${model##*/}"
  model="$(printf '%b' "${model//%/\\x}")"
  model="$(printf '%s' "${model}" | tr 'A-Z ' 'a-z-')"
  [[ -n "${model}" ]] || return 1
  printf '%s' "${model}"
}

# ppd_for_uri sucht die Gutenprint-PPD zum Modell, über die Bezeichnung statt
# einer fest eingetragenen PPD, damit auch ein Schwestermodell passt.
ppd_for_uri() {
  local key
  key="$(model_key "$1")" || return 1
  [[ -n "${key}" ]] || return 1
  lpinfo -m 2>/dev/null | awk -v full="//${key}/" -v tail="-${key}/" '
    $1 ~ /^gutenprint/ && (index($1, full) > 0 || index($1, tail) > 0) { print $1 }
  '
}

setup_printer_queue() {
  command -v lpinfo >/dev/null 2>&1 || { log "lpinfo fehlt, kein Drucker"; return 1; }
  if lpstat -p "${PRINT_QUEUE}" >/dev/null 2>&1; then
    return 0
  fi
  local uris ppds
  mapfile -t uris < <(detect_printer_uri)
  if [[ ${#uris[@]} -eq 0 ]]; then
    log "kein Drucker am USB; die Box läuft im Testbetrieb"
    return 1
  fi
  if [[ ${#uris[@]} -gt 1 ]]; then
    log "mehrere USB-Drucker, bitte von Hand einrichten: ${uris[*]}"
    return 1
  fi
  mapfile -t ppds < <(ppd_for_uri "${uris[0]}")
  if [[ ${#ppds[@]} -ne 1 ]]; then
    log "zu ${uris[0]} passt nicht genau eine Gutenprint-PPD (${#ppds[@]}); bitte von Hand einrichten"
    return 1
  fi
  log "Warteschlange ${PRINT_QUEUE} einrichten (${ppds[0]})"
  # abort-job: Sonst wiederholt CUPS einen gescheiterten Auftrag selbsttätig
  # und druckt dasselbe Bild ein zweites Mal.
  lpadmin -p "${PRINT_QUEUE}" -v "${uris[0]}" -m "${ppds[0]}" \
    -o printer-error-policy=abort-job -o printer-is-shared=false -E || return 1
  cupsenable "${PRINT_QUEUE}"
  cupsaccept "${PRINT_QUEUE}"
  local ppd="/etc/cups/ppd/${PRINT_QUEUE}.ppd"
  if [[ -r "${ppd}" ]] && ! grep -q "^\*ImageableArea ${REQUIRED_PAGE_SIZE}/" "${ppd}"; then
    log "die PPD kennt das Format ${REQUIRED_PAGE_SIZE} nicht; eventprint kann darauf nicht drucken"
    return 1
  fi
  return 0
}

# Steht die Warteschlange, kennt eventprint sie auch: als Vorgabe in
# /etc/default/eventprint, die gilt, solange in den Einstellungen nichts
# steht. Ohne diese Zeile lief eine Box mit fertigem Drucker im Testbetrieb.
if setup_printer_queue && ! grep -q '^EVENTPRINT_PRINTER=' /etc/default/eventprint; then
  log "Drucker ${PRINT_QUEUE} in /etc/default/eventprint eintragen"
  printf 'EVENTPRINT_PRINTER=%s\n' "${PRINT_QUEUE}" >>/etc/default/eventprint
fi

exit 0
