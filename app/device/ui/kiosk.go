package uidevice

import (
	"fmt"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/asset"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/ui"

	"github.com/torbenschinke/eventprint/app/camera"
	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/app/relay"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// kioskIdle schließt die Druckauswahl, wenn niemand mehr davorsteht. Sonst
// fände der nächste Gast das Foto eines anderen vor.
const kioskIdle = 30 * time.Second

// kioskData ist der Stand des Kiosk-Bildschirms.
type kioskData struct {
	photos   []photo.Location
	address  relay.Address
	queued   int
	printing bool
	camera   camera.Status
	paper    int
}

// guided ist der geführte Zugriff der Feier: die Statusleiste bleibt, das
// Kontrollzentrum bietet nur "Betreuung" und "Feier beenden", und beides
// fragt nach der Betreuer-PIN, die eventprint selbst prüft. Sie schaltet
// zugleich die Rechte der Betreuung frei.
func (a *App) guided() kiosk.GuidedAccess {
	return kiosk.GuidedAccess{
		StatusBar: true,
		End:       "Feier beenden",
		Digits:    device.PinLength,
		Unlock:    func(code string) error { return a.dev.Device.Unlock(a.dev.Subject(), code) },
		Ended:     a.partyEnded,
	}
}

// startParty geht nach dem Start der Feier in den geführten Zugriff.
func (a *App) startParty() {
	a.modeChanged()
	a.k.StartGuidedAccess(appParty, a.guided())
}

// resumeParty geht in den geführten Zugriff, wenn die Feier noch läuft:
// nach einem Neustart des Programms, nicht der Box.
func (a *App) resumeParty() {
	if p, err := a.dev.Device.CurrentKiosk(a.dev.Subject()); err == nil && p.Active() {
		a.k.StartGuidedAccess(appParty, a.guided())
	}
}

// partyEnded beendet die Feier, nachdem die Betreuung sie im
// Kontrollzentrum beendet hat. Gelingt das nicht, geht es zurück in den
// geführten Zugriff: Die Feier läuft weiter.
func (a *App) partyEnded() {
	if a.fail(a.dev.Device.StopKiosk(a.dev.Subject())) {
		a.k.StartGuidedAccess(appParty, a.guided())
		return
	}

	a.modeChanged()
}

// stopParty beendet die Feier aus dem Menü der Betreuung.
func (a *App) stopParty() {
	if a.fail(a.dev.Device.StopKiosk(a.dev.Subject())) {
		return
	}

	a.modeChanged()
	a.k.EndGuidedAccess()
}

// partyScreen ist der Bildschirm der Feier.
func (a *App) partyScreen(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	rev := ctx.Read(st.photos)
	ctx.Read(st.mode)
	k, _ := a.dev.Device.CurrentKiosk(a.dev.Subject())

	res := xgift.UseResource[kioskData](ctx, "kiosk")
	res.LoadKeyed([2]int{tick, rev}, func() (kioskData, error) { return a.loadKiosk(k) })
	d := res.Value()

	g := a.gallery("kiosk")
	if a.refill("kiosk", locationKey(d.photos)) && res.Err() == nil {
		fillGallery(g, d.photos)
	}

	queue := gift.View(ui.Box().Frame(1, 1))
	if d.printing || d.queued > 0 {
		label := "Wird gedruckt"
		if d.queued > 1 {
			label = fmt.Sprintf("Wird gedruckt · noch %d in der Warteschlange", d.queued-1)
		}

		queue = ui.HStack(
			ui.ProgressBar(0).Indeterminate().Tint(ui.ColorAccent).Frame(80, 6),
			body(label, sizeSubhead),
		).Gap(12).Align(geom.Center).
			PaddingInsets(geom.Insets{Left: 16, Right: 16, Top: 10, Bottom: 10}).
			Background(kioskCard).CornerRadius(24)
	}

	var grid gift.View
	if len(d.photos) == 0 {
		grid = ui.VStack(
			ui.Icon(outline.CameraPhoto).Size(64).Foreground(kioskMuted),
			body("Noch keine Fotos. Das erste Bild von Kamera oder Handy erscheint hier.", sizeTitle3).Foreground(kioskMuted).MaxLines(2),
		).Gap(16).Align(geom.Center).Flex(1)
	} else {
		grid = ui.ImageGallery(g).
			Layout(brickRows(rowHeight()).Gap(pick(14, 8))).
			Tile(ui.TileStyle{CornerRadius: pick(16, 10), Palette: []ui.Color{kioskCard, kioskRaised}}).
			// Vorladen über den sichtbaren Rand hinaus, damit beim Wischen
			// keine leeren Kacheln hereinkommen.
			Overscan(400).
			OnSelect(func(id asset.ID) {
				xgift.ShowSelection(g, nil)
				st.kioskPhoto.Set(photo.ID(id))
				st.kioskTemplate.Set(defaultTemplate(k))
				st.kioskCopies.Set(1)
				a.kioskOpened = time.Now()
				a.openSheet(SheetKioskPrint)
			}).
			Flex(1)
	}

	return ui.VStack(
		ui.HStack(
			ui.VStack(
				title(k.Title, pick(sizeLargeTitle, sizeTitle1)).Foreground(white).MaxLines(1),
				body("Tippe auf ein Foto, um es zu drucken", pick(sizeTitle3, sizeSubhead)).Foreground(kioskMuted),
			).Gap(pick(6, 2)).Flex(1),
			queue,
		).Gap(16).Align(geom.BottomLeading).PaddingInsets(geom.Insets{Top: pick(18, 6), Left: gutter(), Right: gutter(), Bottom: pick(20, 10)}),
		ui.VStack(xgift.HStretch(
			xgift.Fill(a.kioskInvite(d)).Width(inviteWidth()),
			grow(grid),
		).Gap(pick(32, 14)).Flex(1)).PaddingInsets(geom.Insets{Left: gutter(), Right: gutter(), Bottom: pick(32, 12)}).Flex(1),
	).Background(kioskBg).Flex(1)
}

func defaultTemplate(k device.Kiosk) printing.TemplateID {
	if len(k.Layouts) > 0 {
		for _, t := range k.Layouts {
			if t == printing.TemplatePolaroid {
				return t
			}
		}

		return k.Layouts[0]
	}

	return printing.TemplatePolaroid
}

// loadKiosk liest, was der Kiosk zeigt – mit den Rechten des Gastes.
func (a *App) loadKiosk(k device.Kiosk) (kioskData, error) {
	var d kioskData
	subject := a.dev.Subject()

	list, err := a.dev.Photos.FindEvent(subject, k.Event, 500)
	if err != nil {
		return d, err
	}

	ids := make([]photo.ID, 0, len(list))
	for _, p := range list {
		ids = append(ids, p.ID)
	}

	if d.photos, err = a.dev.Photos.Locate(subject, ids...); err != nil {
		return d, err
	}

	d.address, _ = a.dev.Relay.UploadAddress(subject, false)

	if seq, err := a.dev.Printing.FindAllJobs(subject); err == nil {
		cutoff := time.Now().Add(-time.Hour)
		for job, err := range seq {
			if err != nil || job.CreatedAt.Before(cutoff) {
				break
			}

			if !job.State.Done() {
				d.queued++
				d.printing = d.printing || job.State == printing.StatePrinting
			}
		}
	}

	if a.dev.Camera != nil {
		d.camera = a.dev.Camera.Status()
	}

	return d, nil
}

// kioskInvite ist die Einladung, eigene Fotos zu senden. Die Betreuung
// kommt über das Kontrollzentrum herein, nicht über den Code.
func (a *App) kioskInvite(d kioskData) gift.View {
	// Der Code so groß, wie Breite und Höhe der Karte es zulassen: Je
	// größer, desto weiter weg lässt er sich scannen.
	edge := pick(236, clamp(min(inviteWidth()-28, vh()-260), 120, 236))

	var code gift.View
	if d.address.URL != "" {
		code = xgift.QRCode(d.address.URL, edge)
	} else {
		code = ui.VStack(
			title("Gerade nicht möglich", pick(sizeBody, sizeSubhead)).Foreground(white),
			body(orDash(d.address.Problem), pick(sizeSubhead, sizeFootnote)).Foreground(kioskMuted).MaxLines(3).Align(ui.AlignCenter),
		).Gap(8).Align(geom.Center).Frame(edge, edge).Background(kioskRaised).CornerRadius(16).Padding(pick(16, 10))
	}

	door := code

	cam := "Kamera nicht verbunden"
	camColor := kioskMuted
	if d.camera.State == camera.StateConnected {
		cam, camColor = "Kamera bereit", ui.RGB(0x34, 0xC7, 0x59)
	}

	chip := func(dot ui.Color, label string) gift.View {
		return ui.HStack(
			ui.Box().Frame(8, 8).Background(dot).CornerRadius(4),
			body(label, sizeSubhead).Foreground(white),
		).Gap(6).Align(geom.Center).
			PaddingInsets(geom.Insets{Left: 12, Right: 12, Top: 6, Bottom: 6}).
			Background(kioskRaised).CornerRadius(16)
	}

	return ui.VStack(
		title("Eigene Fotos drucken", pick(sizeTitle2, sizeBody)).Foreground(white),
		body("Scannen · Foto wählen · abholen", pick(sizeBody, sizeFootnote)).Foreground(kioskMuted),
		door,
		fill(),
		ui.HStack(chip(camColor, cam)).Gap(8),
	).Gap(pick(14, 8)).Align(geom.Center).Padding(pick(26, 14)).
		Background(kioskCard).CornerRadius(pick(28, 20))
}

// inviteWidth ist die Breite der Einladungskarte neben den Fotos.
func inviteWidth() float32 { return pick(360, clamp(vw()*0.34, 240, 300)) }

// kioskPrintSheet fragt den Gast nach dem Layout und druckt.
func (a *App) kioskPrintSheet(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	id := ctx.Read(st.kioskPhoto)
	tpl := ctx.Read(st.kioskTemplate)
	copies := ctx.Read(st.kioskCopies)

	k, _ := a.dev.Device.CurrentKiosk(a.dev.Subject())

	left := kioskIdle - time.Since(a.kioskOpened)
	if left <= 0 {
		xgift.Post(func() { a.dismissSheet() })
	}

	_ = tick

	preview := xgift.UseResource[[]byte](ctx, "preview")
	preview.LoadKeyed([2]any{id, tpl}, func() ([]byte, error) {
		return a.dev.Printing.Preview(a.dev.Subject(), printing.PreviewCmd{Photos: []photo.ID{id}, Layout: tpl.Layout(), MaxEdge: int(700)})
	})

	// Das Blatt so hoch, wie der Dialog es erlaubt, im Verhältnis 2 : 3.
	ph := pick(450, clamp(vh()-24-2*16-2*12, 200, 450))
	pw := ph * 2 / 3

	var paper gift.View = ui.Box().Frame(pw, ph).Background(kioskRaised)
	if data := preview.Value(); len(data) > 0 {
		paper = ui.Image(xgift.Memory(data)).Fit(ui.FitContain).Frame(pw, ph)
	}

	touch := func(fn func()) func() {
		return func() {
			a.kioskOpened = time.Now()
			fn()
		}
	}

	layouts := k.Layouts
	if len(layouts) == 0 {
		layouts = []printing.TemplateID{printing.TemplateFull, printing.TemplatePassepartout, printing.TemplatePolaroid}
	}

	cards := []gift.View{}
	for _, t := range layouts {
		border := ui.Border{Width: 3, Color: kioskRaised}
		if t == tpl {
			border = ui.Border{Width: 3, Color: ui.ColorAccent}
		}

		style := ui.ButtonStyle{Background: kioskRaised, Border: border, CornerRadius: 22}
		cards = append(cards, ui.Button(
			ui.Text(printing.TemplateByID(t).Name).FontSize(pick(sizeTitle3, sizeSubhead)).Font(boldFont).Foreground(white).MaxLines(1),
			touch(func() { st.kioskTemplate.Set(t) }),
		).Style(style).HoverStyle(style).PressedStyle(style).MinHeight(pick(96, 60)).Flex(1))
	}

	maxCopies := max(k.MaxCopies, 1)

	return ui.HStack(
		ui.VStack(paper).Align(geom.Center).Padding(pick(30, 12)).Background(kioskRaised).CornerRadius(pick(22, 16)),
		ui.VStack(
			ui.HStack(
				title("Wie soll dein Foto aussehen?", pick(sizeLargeTitle, sizeTitle3)).Foreground(white).MaxLines(2).Flex(1),
				body(fmt.Sprintf("schließt in %d s", int(left.Seconds())), pick(sizeSubhead, sizeCaption)).Foreground(kioskMuted),
			).Align(geom.Center),
			ui.HStack(cards...).Gap(pick(16, 8)),
			ui.HStack(
				title("Anzahl", pick(sizeTitle3, sizeBody)).Foreground(white).Flex(1),
				xgift.Stepper(copies, 1, maxCopies, pick(sizeTitle2, sizeBody), func(v int) { touch(func() { st.kioskCopies.Set(v) })() }),
				body(fmt.Sprintf("höchstens %d", maxCopies), pick(sizeSubhead, sizeCaption)).Foreground(kioskMuted),
			).Gap(pick(16, 8)).Align(geom.Center).Padding(pick(16, 8)).Background(kioskRaised).CornerRadius(18),
			fill(),
			ui.HStack(
				filled("Abbrechen", kioskRaised, white, func() { a.dismissSheet() }),
				filled("Drucken", ui.ColorAccent, ink, func() {
					_, err := a.dev.Printing.PrintSimple(a.dev.Subject(), printing.SimpleCmd{Photo: id, Template: tpl, Copies: copies})
					if a.fail(err) {
						return
					}

					a.dismissSheet()
					a.show("Dein Foto wird gedruckt. Abholen am Drucker.")
				}).Flex(1),
			).Gap(pick(16, 10)),
		).Gap(pick(22, 10)).Flex(1),
	).Gap(pick(40, 16)).Padding(pick(36, 16)).
		Frame(min(1140, vw()-24), min(620, vh()-24)).Background(kioskCard).CornerRadius(pick(32, 20))
}

// operatorSheet ist das Menü der Betreuung im Kiosk.
func (a *App) operatorSheet(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	k, _ := a.dev.Device.CurrentKiosk(a.dev.Subject())

	res := xgift.UseResource[jobsData](ctx, "jobs")
	res.LoadKeyed(tick/2, func() (jobsData, error) { return a.loadJobs("", 8) })
	d := res.Value()

	rows := []gift.View{}
	for _, job := range d.jobs {
		rows = append(rows, a.jobRow(job, d.thumbs, func() {}))
	}

	return sheetCard(760,
		ui.HStack(title("Betreuung", sizeTitle1).Flex(1), secondary("Sperren", func() {
			a.dev.Relock()
			a.dismissSheet()
		})).Align(geom.Center),
		a.printerCard(d, func() {}),
		ui.VScroll(ui.VStack(rows...)).MaxHeight(240).Background(ui.ColorBackground).CornerRadius(14),
		ui.HStack(
			secondary("Fotos auf USB-Stick kopieren", func() {
				a.exportEvent = k.Event
				a.exportAll = false
				a.openSheet(SheetExport)
			}),
			fill(),
			filled("Feier beenden", red, white, a.stopParty),
		).Gap(12).Align(geom.Center),
		muted("Die Freischaltung endet nach zehn Minuten von selbst. Ausschalten der Box führt ebenfalls zurück in den Heimbetrieb.", sizeFootnote).MaxLines(2),
	)
}
