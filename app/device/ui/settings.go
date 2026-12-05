package uidevice

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/ui"

	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/nas"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/app/relay"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// page ist eine Seite von eventprint in den Einstellungen des Kiosks: Sie
// liest die Einstellungen des Geräts und speichert, was sie ändert.
func (a *App) page(view func(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View) func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	return func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
		ctx.Read(a.st.fit)
		rev := ctx.State("rev", 0)
		res := xgift.UseResource[device.Settings](ctx, "settings")
		res.LoadKeyed(ctx.Read(rev), func() (device.Settings, error) { return a.dev.Device.LoadSettings(a.dev.Subject()) })

		save := func(fn func(*device.Settings)) {
			if _, err := a.dev.Device.SaveSettings(a.dev.Subject(), fn); !a.fail(err) {
				rev.Set(rev.Get() + 1)
			}
		}

		// Auf großen Bildschirmen eine Spalte, damit Zeilen nicht über die
		// ganze Breite laufen.
		column := ui.VStack(view(ctx, a.st, res.Value(), save))
		if !compact {
			column = column.MaxWidth(760)
		}

		return column
	}
}

// --- Drucker ----------------------------------------------------------------

func (a *App) printerSettings(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View {
	queues := xgift.UseResource[[]string](ctx, "queues")
	queues.LoadOnce(func() ([]string, error) {
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		return a.dev.Queues.List(c)
	})

	chips := []gift.View{xgift.Chip("Testbetrieb", s.Printer.Queue == "", sizeSubhead, blue, func() {
		save(func(s *device.Settings) { s.Printer.Queue = "" })
	})}

	names := slices.Clone(queues.Value())
	if s.Printer.Queue != "" && !slices.Contains(names, s.Printer.Queue) {
		names = append(names, s.Printer.Queue)
	}

	for _, q := range names {
		chips = append(chips, xgift.Chip(strings.ReplaceAll(q, "_", " "), s.Printer.Queue == q, sizeSubhead, blue, func() {
			save(func(s *device.Settings) { s.Printer.Queue = q })
		}))
	}

	speed := 0
	if s.Printer.Speed() == printing.SpeedNormal {
		speed = 1
	}

	return ui.VStack(
		section("WARTESCHLANGE",
			ui.HScroll(chips...).Gap(8).PaddingInsets(geom.Insets{Left: 16, Right: 16, Top: 8, Bottom: 8}),
		),
		muted("Im Testbetrieb laufen Aufträge durch, ohne dass etwas gedruckt wird.", sizeFootnote).PaddingInsets(geom.Insets{Left: 16}),
		section("DRUCK",
			ui.Row("Geschwindigkeit").Subtitle("Langsam färbt kräftiger").Accessory(
				ui.SegmentedControl(speed, []string{"Langsam", "Normal"}, func(i int) {
					save(func(s *device.Settings) {
						s.Printer.PrintSpeed = printing.SpeedLow
						if i == 1 {
							s.Printer.PrintSpeed = printing.SpeedNormal
						}
					})
				}).Capsule(true).FontSize(sizeSubhead).Frame(220, controlHeight)),
			ui.Row("Ausschnitt auf Gesichter").Subtitle("Vorgabe für neue Druckvorgänge").Accessory(
				ui.Toggle(s.FaceCrop, func(v bool) { save(func(s *device.Settings) { s.FaceCrop = v }) })),
		),
		section("PAPIER",
			ui.Row("Vorrat").Value(fmt.Sprintf("%d von %d Blatt", s.PaperLeft, s.PaperCapacity)),
			ui.Row("Blatt je Set").Accessory(xgift.Stepper(s.PaperCapacity, 10, 200, sizeBody, func(v int) {
				save(func(s *device.Settings) { s.PaperCapacity = v })
			})),
			ui.Row("Neues Set eingelegt").Chevron(outline.AngleRight).OnTap(func() {
				if _, err := a.dev.Device.RefillPaper(a.dev.Subject()); !a.fail(err) {
					save(func(*device.Settings) {})
					a.show("Papiervorrat zurückgesetzt.")
				}
			}),
		),
		secondary("Druckaufträge ansehen", func() { a.open(appJobs) }),
	).Gap(18)
}

// --- Handy-Upload -----------------------------------------------------------

func (a *App) uploadSettings(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View {
	tick := ctx.Read(st.tick)
	urlEd := ui.Editor(ctx, "relayurl", s.RelayURL)
	mailEd := ui.Editor(ctx, "relaymail", s.RelayAccount)
	tokenEd := ui.Editor(ctx, "relaytoken", "")

	// Die Kopplung: erst Mailadresse, dann Code. Der Stand gehört diesem
	// Bildschirm; wer ihn verlässt, fängt neu an.
	pending := ctx.State("pairing", relay.Pairing{})
	code := ctx.State("code", "")
	busy := ctx.State("busy", false)
	manual := ctx.State("manual", false)
	ctx.Read(pending)
	ctx.Read(busy)

	addr := xgift.UseResource[relay.Address](ctx, "addr")
	addr.LoadKeyed(tick/2, func() (relay.Address, error) { return a.dev.Relay.UploadAddress(a.dev.Subject(), true) })

	var qr gift.View = muted(orDash(addr.Value().Problem), sizeSubhead).MaxLines(3)
	if link := addr.Value().URL; link != "" {
		qr = ui.HStack(xgift.QRCode(link, pick(140, 110)), muted(link, sizeFootnote).MaxLines(4).Flex(1)).Gap(16).Align(geom.Center)
	}

	request := func() {
		cmd := relay.BeginPairingCmd{URL: urlEd.Text(), Mail: mailEd.Text(), Device: s.EventTitle}
		busy.Set(true)
		go func() {
			c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			p, err := a.dev.Relay.BeginPairing(a.dev.Subject(), c, cmd)
			xgift.Post(func() {
				busy.Set(false)
				if a.fail(err) {
					return
				}

				code.Set("")
				pending.Set(p)
			})
		}()
	}

	confirm := func(entered string) {
		p := pending.Get()
		busy.Set(true)
		go func() {
			c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			outcome, err := a.dev.Relay.CompletePairing(a.dev.Subject(), c, p, entered)
			xgift.Post(func() {
				busy.Set(false)
				code.Set("")
				if a.fail(err) {
					return
				}

				switch outcome {
				case relay.PairingPaired:
					pending.Set(relay.Pairing{})
					save(func(*device.Settings) {})
					a.show("Verbunden mit " + p.Mail + ". Gäste können jetzt Fotos senden.")
				case relay.PairingExpired:
					pending.Set(relay.Pairing{})
					a.show("Der Code ist abgelaufen. Fordere einen neuen an.")
				case relay.PairingLocked:
					pending.Set(relay.Pairing{})
					a.show("Zu viele falsche Versuche. Fordere einen neuen Code an.")
				default:
					a.show("Der Code stimmt nicht. Bitte noch einmal.")
				}
			})
		}()
	}

	field := func(ed *ui.TextEditor, placeholder string) gift.View {
		return rowField(ui.TextField(ed).Placeholder(placeholder).FontSize(sizeBody).Frame(pick(380, 300), controlHeight))
	}

	var account []gift.View
	switch p := pending.Get(); {
	case p.ID != "":
		account = []gift.View{
			body("Wir haben einen Code an "+p.Mail+" geschickt – falls es dazu ein Konto gibt. Er gilt 30 Minuten.", sizeSubhead).MaxLines(3),
			ui.HStack(fill(), xgift.PinPad(6, ctx.Read(code), pick(64, 50), code.Set, confirm), fill()),
			ui.HStack(
				link("Andere Adresse", func() { pending.Set(relay.Pairing{}) }),
				fill(),
				link("Neuen Code anfordern", request),
			).Align(geom.Center),
		}
		if busy.Get() {
			account = append(account, muted("Einen Moment …", sizeSubhead))
		}
	default:
		status := "Nicht verbunden"
		switch {
		case s.RelayToken != "" && s.RelayAccount != "":
			status = "Verbunden mit " + s.RelayAccount
		case s.RelayToken != "":
			status = "Verbunden mit einem von Hand eingetragenen Token"
		}

		label := "Code per Mail anfordern"
		if s.RelayToken != "" {
			label = "Mit anderem Konto koppeln"
		}

		if busy.Get() {
			label = "Wird angefordert …"
		}

		account = []gift.View{
			section("KONTO",
				ui.Row(status),
				ui.Row("Mailadresse").Accessory(field(mailEd, "du@example.de")),
			),
			muted("Trage die Adresse deines Kontos beim Upload-Dienst ein. Du bekommst einen sechsstelligen Code per Mail und tippst ihn hier ein – die Box holt sich ihren Zugang dann selbst.", sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
			primary(label, request).Disabled(busy.Get()),
		}
	}

	rows := []gift.View{
		section("ZUSTAND", ui.Row("").Accessory(qr)),
		section("UPLOAD-DIENST", ui.Row("Adresse").Accessory(field(urlEd, "https://upload.example.de"))),
	}
	rows = append(rows, account...)

	// Der alte Weg bleibt, versteckt: für Dienste ohne Mailversand oder
	// wenn ein Administrator ein Token vorbereitet hat.
	if ctx.Read(manual) {
		rows = append(rows,
			section("TOKEN VON HAND", ui.Row("Token").Accessory(field(tokenEd, "Zugangstoken"))),
			primary("Token speichern", func() {
				url, token := strings.TrimSpace(urlEd.Text()), strings.TrimSpace(tokenEd.Text())
				save(func(s *device.Settings) { s.RelayURL, s.RelayToken, s.RelayAccount = url, token, "" })
				tokenEd.SetText("")
				a.show("Gespeichert. Die Verbindung wird neu aufgebaut.")
			}),
		)
	} else {
		rows = append(rows, link("Token von Hand eintragen", func() { manual.Set(true) }))
	}

	return ui.VStack(rows...).Gap(pick(18, 12))
}

// --- Konten & Quellen -------------------------------------------------------

func (a *App) sourceSettings(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View {
	camera := "abgeschaltet"
	if a.dev.Camera != nil {
		cs := a.dev.Camera.Status()
		camera = "keine Kamera"
		if cs.Model != "" {
			camera = cs.Model
		}
	}

	return ui.VStack(
		gift.Component("nas", func(ctx *gift.Context) gift.View { return a.nasSettings(ctx, st, s, save) }),
		section("WEITERE QUELLEN",
			ui.Row("Handy-Upload per QR").Subtitle("über den öffentlichen Upload-Dienst").Value("immer an"),
			ui.Row("USB-Stick").Subtitle("erscheint unter Fotos, sobald eingesteckt").Value("automatisch"),
			ui.Row("Kamera per USB").Subtitle("Aufnahmen landen im Eingang").Value(camera),
		),
	).Gap(18)
}

// nasSettings richtet die Netzwerkfreigabe ein: Adresse, Benutzer und
// Kennwort eintragen, anmelden, eine der gefundenen Freigaben antippen.
// Gespeichert wird erst mit der Wahl der Freigabe, also erst, wenn die
// Anmeldung geklappt hat.
func (a *App) nasSettings(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View {
	cfg := s.NAS.Normalized()
	hostEd := ui.Editor(ctx, "nashost", cfg.Host)
	userEd := ui.Editor(ctx, "nasuser", cfg.User)
	passEd := ui.Editor(ctx, "naspass", "")
	rev := ctx.State("rev", 0)
	searched := ctx.State("searched", false)

	// Ist ein NAS eingerichtet, zeigt die Box, ob es gerade erreichbar ist.
	status := xgift.UseResource[nas.Listing](ctx, "status")
	if cfg.Configured() {
		status.LoadKeyed([2]any{cfg, ctx.Read(rev)}, func() (nas.Listing, error) {
			c, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			return a.dev.NAS.Browse(a.dev.Subject(), c, ".")
		})
	}

	typed := func() nas.Config {
		return nas.Config{Host: hostEd.Text(), User: userEd.Text(), Password: passEd.Text()}.Normalized()
	}

	shares := xgift.UseResource[[]string](ctx, "shares")
	search := func() {
		want := typed()
		searched.Set(true)
		shares.Load(func() ([]string, error) {
			c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			return a.dev.NAS.Shares(a.dev.Subject(), c, want)
		})
	}

	choose := func(share string) {
		want := typed()
		save(func(s *device.Settings) {
			pw := want.Password
			if old := s.NAS.Normalized(); pw == "" && old.Host == want.Host && old.User == want.User {
				pw = old.Password
			}

			s.NAS = nas.Config{Host: want.Host, User: want.User, Password: pw, Share: share}
		})

		passEd.SetText("")
		searched.Set(false)
		rev.Set(rev.Get() + 1)
		a.show("NAS eingerichtet: " + share + " auf " + want.Host)
	}

	field := func(ed *ui.TextEditor, placeholder string) gift.View {
		return rowField(ui.TextField(ed).Placeholder(placeholder).FontSize(sizeBody).Frame(380, controlHeight))
	}

	passHint := "Kennwort"
	if cfg.Password != "" {
		passHint = "gespeichert – leer lassen"
	}

	var rows []gift.View
	if cfg.Configured() {
		state := "wird geprüft …"
		switch {
		case status.Err() != nil:
			state = status.Err().Error()
		case status.Loaded():
			l := status.Value()
			state = fmt.Sprintf("erreichbar · %d Ordner · %d Bilder oben", len(l.Folders), len(l.Images))
		}

		rows = append(rows,
			ui.Row(cfg.Title()).Subtitle(state).Value("✓"),
			ui.Row("Fotos durchsuchen").Chevron(outline.AngleRight).OnTap(func() { a.openLibrary(photo.ScopeAll, sourceNAS) }),
		)
	}

	rows = append(rows,
		ui.Row("Adresse").Accessory(field(hostEd, "diskstation.local oder 192.168.178.20")),
		ui.Row("Benutzer").Accessory(field(userEd, "Benutzer auf dem NAS")),
		ui.Row("Kennwort").Accessory(field(passEd, passHint)),
	)

	var found gift.View = ui.Box().Frame(1, 1)
	switch {
	case !ctx.Read(searched):
	case shares.Loading() || !shares.Loaded():
		found = muted("Anmelden …", sizeSubhead).PaddingInsets(geom.Insets{Left: 16})
	case shares.Err() != nil:
		found = body(shares.Err().Error(), sizeSubhead).MaxLines(3).Foreground(red).PaddingInsets(geom.Insets{Left: 16})
	case len(shares.Value()) == 0:
		found = muted("Angemeldet, aber dieser Benutzer sieht keine Freigabe.", sizeSubhead).PaddingInsets(geom.Insets{Left: 16})
	default:
		chips := []gift.View{muted("Freigabe wählen:", sizeSubhead)}
		for _, name := range shares.Value() {
			chips = append(chips, xgift.Chip(name, name == cfg.Share, sizeSubhead, blue, func() { choose(name) }))
		}

		found = ui.HScroll(chips...).Gap(8).PaddingInsets(geom.Insets{Left: 16, Right: 16}).MinHeight(controlHeight)
	}

	actions := []gift.View{primary("Anmelden und Freigaben suchen", search)}
	if cfg.Host != "" {
		actions = append(actions, secondary("NAS entfernen", func() {
			save(func(s *device.Settings) { s.NAS = nas.Config{} })
			hostEd.SetText("")
			userEd.SetText("")
			passEd.SetText("")
			searched.Set(false)
			a.show("NAS entfernt. Übernommene Fotos bleiben auf der Box.")
		}))
	}

	return ui.VStack(
		section("NAS IM HEIMNETZ (SMB)", rows...),
		ui.HStack(actions...).Gap(12),
		found,
		muted("Bei einer Synology DiskStation liegen die Fotos meist in der Freigabe „photo“ oder „home“. Am besten legst du einen eigenen Benutzer an, der die Fotos nur lesen darf: Das Kennwort liegt auf der Speicherkarte der Box.", sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
	).Gap(14)
}

// --- Kiosk ------------------------------------------------------------------

func (a *App) kioskSettings(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View {
	titleEd := ui.Editor(ctx, "eventtitle", s.EventTitle)
	pinEd := ui.Editor(ctx, "pin", "")

	accents := []gift.View{}
	for _, c := range []string{"#E9B949", "#E07A8F", "#7FB7A4", "#9DB4E8"} {
		ring := ui.Border{Width: 1, Color: ui.ColorSeparator}
		if strings.EqualFold(s.Accent, c) {
			ring = ui.Border{Width: 3, Color: blue}
		}

		face := ui.ButtonStyle{Background: parseHex(c, amber), Border: ring, CornerRadius: 20}
		accents = append(accents, ui.Button(ui.Box().Frame(22, 22), func() { save(func(s *device.Settings) { s.Accent = c }) }).
			Style(face).HoverStyle(face).PressedStyle(face).Frame(controlHeight, controlHeight).Label("Farbe "+c))
	}

	layoutChips := []gift.View{}
	defaultChips := []gift.View{}
	for _, t := range printing.Templates() {
		on := slices.Contains(s.KioskLayouts, t.ID)
		layoutChips = append(layoutChips, xgift.Chip(t.Name, on, sizeSubhead, blue, func() {
			save(func(s *device.Settings) {
				if slices.Contains(s.KioskLayouts, t.ID) {
					if len(s.KioskLayouts) > 1 {
						s.KioskLayouts = slices.DeleteFunc(slices.Clone(s.KioskLayouts), func(x printing.TemplateID) bool { return x == t.ID })
					}
				} else {
					s.KioskLayouts = append(slices.Clone(s.KioskLayouts), t.ID)
				}
			})
		}))
		defaultChips = append(defaultChips, xgift.Chip(t.Name, s.KioskDefault == t.ID, sizeSubhead, blue, func() {
			save(func(s *device.Settings) { s.KioskDefault = t.ID })
		}))
	}

	pinState := "nicht festgelegt"
	if s.Pin.Configured() {
		pinState = "festgelegt"
	}

	return ui.VStack(
		ui.HStack(
			xgift.IconTile(outline.WandMagicSparkles, pink, 56),
			muted("Für Feiern: Gäste drucken selbst, deine Mediathek bleibt verborgen. Aktiv bis zum nächsten Neustart.", sizeSubhead).MaxLines(3).Flex(1),
			primary("Kiosk starten …", func() {
				if t := strings.TrimSpace(titleEd.Text()); t != s.EventTitle {
					save(func(s *device.Settings) { s.EventTitle = t })
				}

				a.openSheet(SheetKioskStart)
			}),
		).Gap(16).Align(geom.Center).Padding(18).Background(ui.ColorSurface).CornerRadius(14),
		section("VERANSTALTUNG",
			ui.Row("Titel").Accessory(rowField(ui.TextField(titleEd).Placeholder("z. B. Hochzeit Anna & Ben").FontSize(sizeBody).Frame(360, controlHeight)).
				OnSubmit(func(v string) { save(func(s *device.Settings) { s.EventTitle = strings.TrimSpace(v) }) })),
			ui.Row("Eventfarbe").Accessory(ui.HStack(accents...).Gap(6)),
		),
		section("DRUCKEN IM KIOSK",
			ui.Row("Handy-Uploads sofort drucken").Accessory(ui.Toggle(s.PrintUploads, func(v bool) { save(func(s *device.Settings) { s.PrintUploads = v }) })),
			ui.Row("Kamerabilder sofort drucken").Accessory(ui.Toggle(s.PrintCamera, func(v bool) { save(func(s *device.Settings) { s.PrintCamera = v }) })),
			chipRow("Layouts für Gäste", layoutChips),
			chipRow("Vorgabe ohne Wahl", defaultChips),
			ui.Row("Höchstens je Foto").Accessory(xgift.Stepper(s.MaxCopies, 1, 5, sizeBody, func(v int) { save(func(s *device.Settings) { s.MaxCopies = v }) })),
		),
		section("ZUGANG",
			ui.Row("Betreuer-PIN").Value(pinState),
			ui.Row("Neue PIN").Accessory(ui.HStack(
				rowField(ui.TextField(pinEd).Placeholder("6 Ziffern").FontSize(sizeBody).Frame(180, controlHeight)),
				secondary("Festlegen", func() {
					if !a.fail(a.dev.Device.SetPin(a.dev.Subject(), strings.TrimSpace(pinEd.Text()))) {
						pinEd.SetText("")
						save(func(*device.Settings) {})
						a.show("PIN festgelegt.")
					}
				}),
			).Gap(10).Align(geom.Center)),
		),
		muted("Im Kiosk sind Einstellungen und Mediathek gesperrt. Zurück zum Heimbetrieb: das Kontrollzentrum von oben herunterziehen, „Feier beenden“ und die PIN – oder die Box aus- und wieder einschalten. „Betreuung“ dort zeigt Papier, Aufträge und USB-Stick, ohne die Feier zu beenden.", sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
	).Gap(18)
}

// --- Speicher & USB ---------------------------------------------------------

func (a *App) storageSettings(ctx *gift.Context, st *states, s device.Settings) gift.View {
	rev := ctx.State("rev", 0)
	usage := xgift.UseResource[photo.Usage](ctx, "usage")
	usage.LoadKeyed([2]int{ctx.Read(rev), ctx.Read(st.photos)}, func() (photo.Usage, error) { return a.dev.Photos.InspectStorage(a.dev.Subject()) })
	us := usage.Value()

	events := slices.Clone(s.Events)
	slices.Reverse(events)

	rows := []gift.View{}
	for _, e := range events {
		rows = append(rows, ui.Row(e.Title).Subtitle(e.StartedAt.Local().Format(" 02.01.2006 15:04")).
			Chevron(outline.AngleRight).OnTap(func() {
			a.exportEvent = e.ID
			a.exportAll = false
			a.openSheet(SheetExport)
		}).Key(string(e.ID)))
	}

	if len(rows) == 0 {
		rows = append(rows, ui.Row("Noch keine Feier").Subtitle("Fotos aus dem Kiosk erscheinen hier je Feier."))
	}

	return ui.VStack(
		section("SPEICHERKARTE",
			ui.Row("Belegt durch Fotos").Value(fmt.Sprintf("%s · %d Dateien", gib(us.Photos), us.Files)),
			ui.Row("Frei").Value(gib(us.Free)),
			ui.Row("Gesamt").Value(gib(us.Total)),
		),
		section("AUF USB-STICK KOPIEREN",
			append(rows, ui.Row("Alle Fotos").Chevron(outline.AngleRight).OnTap(func() {
				a.exportEvent = ""
				a.exportAll = true
				a.openSheet(SheetExport)
			}))...,
		),
		muted("Stick einstecken, Feier wählen, kopieren. Die Originale landen in einem Ordner mit dem Namen der Feier.", sizeFootnote).MaxLines(2).PaddingInsets(geom.Insets{Left: 16}),
		section("BOX VERLEIHEN",
			ui.Row("").Accessory(body("Alle Bilder löschen", sizeBody).Foreground(red)).
				OnTap(func() { a.openSheet(SheetDeleteAll) }).Key("delete-all"),
		),
		muted("Löscht alle Fotos, Vorschaubilder und abgeschlossenen Druckaufträge. WLAN, Upload-Dienst, Drucker und Kiosk bleiben eingestellt.", sizeFootnote).MaxLines(2).PaddingInsets(geom.Insets{Left: 16}),
	).Gap(18)
}

func gib(b int64) string {
	return strings.Replace(fmt.Sprintf("%.1f GB", float64(b)/1e9), ".", ",", 1)
}

// chipRow ist eine Zeile mit Beschriftung und Chips darunter. Nebeneinander
// passen mehrere Chips auf kleinen Panels nicht in eine Listenzeile; so
// laufen sie seitlich weiter und lassen sich wischen.
func chipRow(label string, chips []gift.View) gift.View {
	return ui.VStack(
		body(label, sizeBody),
		ui.HScroll(chips...).Gap(6),
	).Gap(8).PaddingInsets(geom.Insets{Left: 16, Right: 16, Top: 10, Bottom: 10})
}
