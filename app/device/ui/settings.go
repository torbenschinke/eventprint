package uidevice

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/nas"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/app/relay"
	"github.com/torbenschinke/eventprint/pkg/localerr"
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

	chips := []gift.View{xgift.Chip(tr(txtSetTestMode), s.Printer.Queue == "", sizeSubhead, blue, func() {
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
		section(tr(txtSetQueue),
			ui.HScroll(chips...).Gap(8).PaddingInsets(geom.Insets{Left: 16, Right: 16, Top: 8, Bottom: 8}),
		),
		muted(tr(txtSetTestModeFooter), sizeFootnote).PaddingInsets(geom.Insets{Left: 16}),
		section(tr(txtSetPrint),
			ui.Row(tr(txtSetSpeed)).Subtitle(tr(txtSetSpeedHint)).Accessory(
				ui.SegmentedControl(speed, []string{tr(txtSetSpeedSlow), tr(txtSetSpeedNormal)}, func(i int) {
					save(func(s *device.Settings) {
						s.Printer.PrintSpeed = printing.SpeedLow
						if i == 1 {
							s.Printer.PrintSpeed = printing.SpeedNormal
						}
					})
				}).Capsule(true).FontSize(sizeSubhead).Frame(220, controlHeight)),
			ui.Row(tr(txtSetFaceCrop)).Subtitle(tr(txtSetFaceHint)).Accessory(
				ui.Toggle(s.FaceCrop, func(v bool) { save(func(s *device.Settings) { s.FaceCrop = v }) })),
		),
		section(tr(txtSetPaper),
			ui.Row(tr(txtSetPaperLeft)).Value(trv(txtSetPaperOf, i18n.Int("left", s.PaperLeft), i18n.Int("capacity", s.PaperCapacity))),
			ui.Row(tr(txtSetPaperPerSet)).Accessory(xgift.Stepper(s.PaperCapacity, 10, 200, sizeBody, func(v int) {
				save(func(s *device.Settings) { s.PaperCapacity = v })
			})),
			ui.Row(tr(txtSetPaperRefill)).Chevron(outline.AngleRight).OnTap(func() {
				if _, err := a.dev.Device.RefillPaper(a.dev.Subject()); !a.fail(err) {
					save(func(*device.Settings) {})
					a.show(tr(txtSetPaperReset))
				}
			}),
		),
		secondary(tr(txtSetViewJobs), func() { a.open(appJobs) }),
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

	var qr gift.View = muted(orDash(addr.Value().ProblemIn(ui.Texts())), sizeSubhead).MaxLines(3)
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
					a.show(trv(txtSetPaired, i18n.String("mail", p.Mail)))
				case relay.PairingExpired:
					pending.Set(relay.Pairing{})
					a.show(tr(txtSetCodeExpired))
				case relay.PairingLocked:
					pending.Set(relay.Pairing{})
					a.show(tr(txtSetCodeLocked))
				default:
					a.show(tr(txtSetCodeWrong))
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
			body(trv(txtSetCodeSent, i18n.String("mail", p.Mail)), sizeSubhead).MaxLines(3),
			ui.HStack(fill(), xgift.PinPad(6, ctx.Read(code), pick(64, 50), code.Set, confirm), fill()),
			ui.HStack(
				link(tr(txtSetOtherAddress), func() { pending.Set(relay.Pairing{}) }),
				fill(),
				link(tr(txtSetNewCode), request),
			).Align(geom.Center),
		}
		if busy.Get() {
			account = append(account, muted(tr(txtSetOneMoment), sizeSubhead))
		}
	default:
		status := tr(txtSetNotConnected)
		switch {
		case s.RelayToken != "" && s.RelayAccount != "":
			status = trv(txtSetConnectedTo, i18n.String("account", s.RelayAccount))
		case s.RelayToken != "":
			status = tr(txtSetConnectedToken)
		}

		label := tr(txtSetRequestCode)
		if s.RelayToken != "" {
			label = tr(txtSetPairOther)
		}

		if busy.Get() {
			label = tr(txtSetRequesting)
		}

		account = []gift.View{
			section(tr(txtSetAccount),
				ui.Row(status),
				ui.Row(tr(txtSetMail)).Accessory(field(mailEd, tr(txtSetMailHint))),
			),
			muted(tr(txtSetAccountFooter), sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
			primary(label, request).Disabled(busy.Get()),
		}
	}

	rows := []gift.View{
		section(tr(txtSetStatus), ui.Row("").Accessory(qr)),
		section(tr(txtSetUploadService), ui.Row(tr(txtSetUploadURL)).Accessory(field(urlEd, "https://upload.example.de"))),
	}
	rows = append(rows, account...)

	// Der alte Weg bleibt, versteckt: für Dienste ohne Mailversand oder
	// wenn ein Administrator ein Token vorbereitet hat.
	if ctx.Read(manual) {
		rows = append(rows,
			section(tr(txtSetManualToken), ui.Row(tr(txtSetToken)).Accessory(field(tokenEd, tr(txtSetTokenHint)))),
			primary(tr(txtSetSaveToken), func() {
				url, token := strings.TrimSpace(urlEd.Text()), strings.TrimSpace(tokenEd.Text())
				save(func(s *device.Settings) { s.RelayURL, s.RelayToken, s.RelayAccount = url, token, "" })
				tokenEd.SetText("")
				a.show(tr(txtSetTokenSaved))
			}),
		)
	} else {
		rows = append(rows, link(tr(txtSetEnterToken), func() { manual.Set(true) }))
	}

	return ui.VStack(rows...).Gap(pick(18, 12))
}

// --- Konten & Quellen -------------------------------------------------------

func (a *App) sourceSettings(ctx *gift.Context, st *states, s device.Settings, save func(func(*device.Settings))) gift.View {
	camera := tr(txtSetCameraOff)
	if a.dev.Camera != nil {
		cs := a.dev.Camera.Status()
		camera = tr(txtSetNoCamera)
		if cs.Model != "" {
			camera = cs.Model
		}
	}

	return ui.VStack(
		gift.Component("nas", func(ctx *gift.Context) gift.View { return a.nasSettings(ctx, st, s, save) }),
		section(tr(txtSetMoreSources),
			ui.Row(tr(txtSetPhoneUpload)).Subtitle(tr(txtSetPhoneHint)).Value(tr(txtSetAlwaysOn)),
			ui.Row(tr(txtSetUSBStick)).Subtitle(tr(txtSetUSBHint)).Value(tr(txtSetAutomatic)),
			ui.Row(tr(txtSetUSBCamera)).Subtitle(tr(txtSetUSBCameraHint)).Value(camera),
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
		a.show(trv(txtSetNASReady, i18n.String("share", share), i18n.String("host", want.Host)))
	}

	field := func(ed *ui.TextEditor, placeholder string) gift.View {
		return rowField(ui.TextField(ed).Placeholder(placeholder).FontSize(sizeBody).Frame(380, controlHeight))
	}

	passHint := tr(txtSetPassword)
	if cfg.Password != "" {
		passHint = tr(txtSetPassKept)
	}

	var rows []gift.View
	if cfg.Configured() {
		state := tr(txtSetChecking)
		switch {
		case status.Err() != nil:
			state = localerr.Text(status.Err(), ui.Texts())
		case status.Loaded():
			l := status.Value()
			state = trv(txtSetReachable,
				i18n.String("folders", trn(txtSetNFolders, len(l.Folders))),
				i18n.String("images", trn(txtSetNImages, len(l.Images))))
		}

		rows = append(rows,
			ui.Row(cfg.TitleIn(ui.Texts())).Subtitle(state).Value("✓"),
			ui.Row(tr(txtSetBrowse)).Chevron(outline.AngleRight).OnTap(func() { a.openLibrary(photo.ScopeAll, sourceNAS) }),
		)
	}

	rows = append(rows,
		ui.Row(tr(txtSetNASAddress)).Accessory(field(hostEd, tr(txtSetNASHostHint))),
		ui.Row(tr(txtSetNASUser)).Accessory(field(userEd, tr(txtSetNASUserHint))),
		ui.Row(tr(txtSetPassword)).Accessory(field(passEd, passHint)),
	)

	var found gift.View = ui.Box().Frame(1, 1)
	switch {
	case !ctx.Read(searched):
	case shares.Loading() || !shares.Loaded():
		found = muted(tr(txtSetSigningIn), sizeSubhead).PaddingInsets(geom.Insets{Left: 16})
	case shares.Err() != nil:
		found = body(localerr.Text(shares.Err(), ui.Texts()), sizeSubhead).MaxLines(3).Foreground(red).PaddingInsets(geom.Insets{Left: 16})
	case len(shares.Value()) == 0:
		found = muted(tr(txtSetNoShares), sizeSubhead).PaddingInsets(geom.Insets{Left: 16})
	default:
		chips := []gift.View{muted(tr(txtSetChooseShare), sizeSubhead)}
		for _, name := range shares.Value() {
			chips = append(chips, xgift.Chip(name, name == cfg.Share, sizeSubhead, blue, func() { choose(name) }))
		}

		found = ui.HScroll(chips...).Gap(8).PaddingInsets(geom.Insets{Left: 16, Right: 16}).MinHeight(controlHeight)
	}

	actions := []gift.View{primary(tr(txtSetFindShares), search)}
	if cfg.Host != "" {
		actions = append(actions, secondary(tr(txtSetRemoveNAS), func() {
			save(func(s *device.Settings) { s.NAS = nas.Config{} })
			hostEd.SetText("")
			userEd.SetText("")
			passEd.SetText("")
			searched.Set(false)
			a.show(tr(txtSetNASRemoved))
		}))
	}

	return ui.VStack(
		section(tr(txtSetNASSection), rows...),
		ui.HStack(actions...).Gap(12),
		found,
		muted(tr(txtSetNASFootnote), sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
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
			Style(face).HoverStyle(face).PressedStyle(face).Frame(controlHeight, controlHeight).Label(trv(txtSetAccentLabel, i18n.String("color", c))))
	}

	layoutChips := []gift.View{}
	defaultChips := []gift.View{}
	for _, t := range printing.Templates() {
		on := slices.Contains(s.KioskLayouts, t.ID)
		layoutChips = append(layoutChips, xgift.Chip(templateName(t), on, sizeSubhead, blue, func() {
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
		defaultChips = append(defaultChips, xgift.Chip(templateName(t), s.KioskDefault == t.ID, sizeSubhead, blue, func() {
			save(func(s *device.Settings) { s.KioskDefault = t.ID })
		}))
	}

	mats := []gift.View{}
	for _, m := range printing.Mats() {
		mats = append(mats, xgift.Chip(choiceName(m), s.KioskMat == m.ID, sizeSubhead, blue, func() {
			save(func(s *device.Settings) { s.KioskMat = m.ID })
		}))
	}

	pinState := tr(txtSetPinUnset)
	if s.Pin.Configured() {
		pinState = tr(txtSetPinIsSet)
	}

	return ui.VStack(
		ui.HStack(
			xgift.IconTile(outline.WandMagicSparkles, pink, 56),
			muted(tr(txtSetKioskIntro), sizeSubhead).MaxLines(3).Flex(1),
			primary(tr(txtSetKioskStart), func() {
				if t := strings.TrimSpace(titleEd.Text()); t != s.EventTitle {
					save(func(s *device.Settings) { s.EventTitle = t })
				}

				a.openSheet(SheetKioskStart)
			}),
		).Gap(16).Align(geom.Center).Padding(18).Background(ui.ColorSurface).CornerRadius(14),
		section(tr(txtSetEvent),
			ui.Row(tr(txtSetEventTitle)).Accessory(rowField(ui.TextField(titleEd).Placeholder(tr(txtSetEventHint)).FontSize(sizeBody).Frame(360, controlHeight)).
				OnSubmit(func(v string) { save(func(s *device.Settings) { s.EventTitle = strings.TrimSpace(v) }) })),
			ui.Row(tr(txtSetEventColor)).Accessory(ui.HStack(accents...).Gap(6)),
		),
		section(tr(txtSetKioskPrint),
			ui.Row(tr(txtSetPrintUploads)).Accessory(ui.Toggle(s.PrintUploads, func(v bool) { save(func(s *device.Settings) { s.PrintUploads = v }) })),
			ui.Row(tr(txtSetPrintCamera)).Accessory(ui.Toggle(s.PrintCamera, func(v bool) { save(func(s *device.Settings) { s.PrintCamera = v }) })),
			chipRow(tr(txtSetGuestLayouts), layoutChips),
			chipRow(tr(txtSetLayoutPreset), defaultChips),
			chipRow(tr(txtSetKioskMat), mats),
			ui.Row(tr(txtSetMaxCopies)).Accessory(xgift.Stepper(s.MaxCopies, 1, 5, sizeBody, func(v int) { save(func(s *device.Settings) { s.MaxCopies = v }) })),
		),
		section(tr(txtSetAccess),
			ui.Row(tr(txtSetOperatorPin)).Value(pinState),
			ui.Row(tr(txtSetNewPin)).Accessory(ui.HStack(
				rowField(ui.TextField(pinEd).Placeholder(tr(txtSetPinHint)).FontSize(sizeBody).Frame(180, controlHeight)),
				secondary(tr(txtSetPinApply), func() {
					if !a.fail(a.dev.Device.SetPin(a.dev.Subject(), strings.TrimSpace(pinEd.Text()))) {
						pinEd.SetText("")
						save(func(*device.Settings) {})
						a.show(tr(txtSetPinSaved))
					}
				}),
			).Gap(10).Align(geom.Center)),
		),
		muted(tr(txtSetPinFootnote), sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
		muted(tr(txtSetKioskFooter), sizeFootnote).MaxLines(4).PaddingInsets(geom.Insets{Left: 16}),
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
		at := e.StartedAt.Local()
		rows = append(rows, ui.Row(e.Title).Subtitle(" "+date(at)+" "+clock(at)).
			Chevron(outline.AngleRight).OnTap(func() {
			a.exportEvent = e.ID
			a.exportAll = false
			a.openSheet(SheetExport)
		}).Key(string(e.ID)))
	}

	if len(rows) == 0 {
		rows = append(rows, ui.Row(tr(txtSetNoEvent)).Subtitle(tr(txtSetNoEventHint)))
	}

	return ui.VStack(
		section(tr(txtSetMemoryCard),
			ui.Row(tr(txtSetUsedBy)).Value(trn(txtSetUsedFiles, us.Files, i18n.String("size", gib(us.Photos)))),
			ui.Row(tr(txtSetFree)).Value(gib(us.Free)),
			ui.Row(tr(txtSetTotal)).Value(gib(us.Total)),
		),
		section(tr(txtSetCopyToUSB),
			append(rows, ui.Row(tr(txtSetAllPhotos)).Chevron(outline.AngleRight).OnTap(func() {
				a.exportEvent = ""
				a.exportAll = true
				a.openSheet(SheetExport)
			}))...,
		),
		muted(tr(txtSetCopyFooter), sizeFootnote).MaxLines(2).PaddingInsets(geom.Insets{Left: 16}),
		section(tr(txtSetLendBox),
			ui.Row("").Accessory(body(tr(txtSetDeleteAll), sizeBody).Foreground(red)).
				OnTap(func() { a.openSheet(SheetDeleteAll) }).Key("delete-all"),
		),
		muted(tr(txtSetDeleteFoot), sizeFootnote).MaxLines(2).PaddingInsets(geom.Insets{Left: 16}),
	).Gap(18)
}

// gib ist eine Größe in Gigabyte mit einer Nachkommastelle und dem
// Dezimaltrennzeichen der Sprache: „1,2 GB“ oder „1.2 GB“.
func gib(b int64) string {
	return number(float64(b)/1e9, 1) + " GB"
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
