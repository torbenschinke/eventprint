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

	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/app/relay"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// wallpaper ist das Hintergrundbild des Heimbetriebs: das neueste Foto,
// weichgezeichnet; siehe wallpaper.go.
func (a *App) wallpaper(ctx *gift.Context, st *states) gift.View {
	tone := wallLight
	if a.dark {
		tone = wallDark
	}

	res := xgift.UseResource[*xgift.MemorySource](ctx, "wall")
	res.LoadKeyed([3]any{ctx.Read(st.tick) / 10, ctx.Read(st.photos), tone}, func() (*xgift.MemorySource, error) {
		return wallpaperOf(a.newestPhoto(), tone), nil
	})

	if res.Value() == nil {
		return ui.Box().Background(wallpaper)
	}

	return ui.Image(res.Value()).Fit(ui.FitCover).Placeholder(wallpaper)
}

// newestPhoto ist der Pfad des neuesten Fotos: im Eingang, sonst in der
// Mediathek, sonst keiner.
func (a *App) newestPhoto() string {
	subject := a.dev.Subject()
	for _, scope := range []photo.Scope{photo.ScopeInbox, photo.ScopeAll} {
		all, err := a.dev.Photos.FindAll(subject, photo.Query{Scope: scope})
		if err != nil || len(all) == 0 {
			continue
		}

		if locs, err := a.dev.Photos.Locate(subject, all[0].ID); err == nil && len(locs) > 0 {
			return locs[0].Path
		}
	}

	return ""
}

// status sind die Angaben der Statusleiste.
type status struct {
	paper int
	relay relay.State
}

// statusItems sind die Angaben von eventprint in der Statusleiste des
// Kiosks, vor dem Funknetz: Papier und Upload-Dienst.
func (a *App) statusItems(ctx *gift.Context, k *kiosk.Kiosk) []kiosk.StatusItem {
	tick := ctx.Read(a.st.tick)
	res := xgift.UseResource[status](ctx, "status")
	res.LoadKeyed(tick/5, func() (status, error) { return a.loadStatus(), nil })
	s := res.Value()

	cloud, dot := "Upload", green
	if s.relay != relay.StateReady {
		cloud, dot = "Kein Upload", orange
	}

	return []kiosk.StatusItem{
		{Icon: outline.Printer, Text: fmt.Sprintf("%d Blatt", s.paper)},
		{Icon: outline.CloudArrowUp, Text: cloud, Tint: dot},
	}
}

// loadStatus sammelt die Angaben der Statusleiste. Sie laufen als System:
// Auch ein Gast soll sehen, ob Papier da ist, und die Angaben verraten
// nichts Privates.
func (a *App) loadStatus() status {
	var s status

	if set, err := a.dev.Device.LoadSettings(sys()); err == nil {
		s.paper = set.PaperLeft
	}

	if addr, err := a.dev.Relay.UploadAddress(sys(), true); err == nil {
		s.relay = addr.State
	}

	return s
}

// homeData ist alles, was der Home-Bildschirm zeigt.
type homeData struct {
	inbox    []photo.Location
	unseen   int
	settings device.Settings
	printer  printing.PrinterStatus
	address  relay.Address
}

// homeScreen ist der Home-Bildschirm: oben groß die Uhrzeit und was
// ansteht, daneben der Start in den Kiosk; darunter Eingang, Drucker und
// Handy als Glaskarten. Das Dock darunter zeichnet der Kiosk.
//
// Die Spalten teilen sich die Breite anteilig; auf kleinen Panels wird alles
// knapper, statt aus dem Bild zu laufen.
func (a *App) homeScreen(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	ctx.Read(st.fit)
	ctx.Read(st.mode)

	res := xgift.UseResource[homeData](ctx, "home")
	res.LoadKeyed([2]int{tick / 3, ctx.Read(st.photos)}, func() (homeData, error) { return a.loadHome() })
	d := res.Value()

	pad, gap := gutter(), spacing()
	inner := vw() - 2*pad - 2*gap
	inbox := inner * 0.46

	widgets := xgift.HStretch(
		xgift.Fill(a.inboxWidget(st, d, inbox)).Width(inbox),
		xgift.Fill(a.printerWidget(st, d)).Flex(0.8),
		xgift.Fill(a.phoneWidget(d)).Flex(1.2),
	).Gap(gap).Flex(1)

	return ui.VStack(
		ui.HStack(
			a.greeting(d),
			fill(),
			a.kioskWidget(st, d),
		).Align(geom.Top),
		widgets,
	).Gap(gap).
		PaddingInsets(geom.Insets{Top: pick(8, 2), Left: pad, Right: pad, Bottom: pick(20, 10)})
}

// greeting ist die Uhrzeit groß wie auf einem Sperrbildschirm und darunter,
// was ansteht.
func (a *App) greeting(d homeData) gift.View {
	line := "Keine neuen Fotos"
	switch {
	case d.unseen == 1:
		line = "1 neues Foto wartet im Eingang"
	case d.unseen > 1:
		line = fmt.Sprintf("%d neue Fotos warten im Eingang", d.unseen)
	}

	return ui.VStack(
		ui.Text(time.Now().Format("15:04")).FontSize(pick(sizeDisplay, sizeLargeTitle)).Font(boldFont),
		ui.Text(line).FontSize(pick(sizeTitle3, sizeSubhead)).Font(boldFont).Foreground(ui.ColorSecondaryLabel),
	).Gap(pick(2, 0)).Align(geom.Leading).PaddingInsets(geom.Insets{Left: 4})
}

func (a *App) loadHome() (homeData, error) {
	var d homeData
	subject := a.dev.Subject()

	inbox, err := a.dev.Photos.FindAll(subject, photo.Query{Scope: photo.ScopeInbox})
	if err != nil {
		return d, err
	}

	var ids []photo.ID
	for i, p := range inbox {
		if p.Unseen {
			d.unseen++
		}

		if i < 5 {
			ids = append(ids, p.ID)
		}
	}

	if d.inbox, err = a.dev.Photos.Locate(subject, ids...); err != nil {
		return d, err
	}

	if d.settings, err = a.dev.Device.LoadSettings(subject); err != nil {
		return d, err
	}

	d.printer, _ = a.dev.Printing.Diagnose(subject)
	d.address, _ = a.dev.Relay.UploadAddress(subject, true)

	return d, nil
}

func (a *App) inboxWidget(st *states, d homeData, width float32) gift.View {
	// So viele Vorschaubilder, wie mit mindestens 90 Punkten nebeneinander
	// passen, höchstens fünf; ihre Kante füllt dann die Zeile.
	inner := width - 2*pick(22, 14)
	gap := pick(12, 8)
	n := clamp(float32(int((inner+gap)/(90+gap))), 1, 5)
	edge := min((inner-gap*(n-1))/n, pick(170, 120), vh()*0.25)

	thumbs := []gift.View{}
	for i, loc := range d.inbox {
		if float32(i) >= n {
			break
		}

		thumbs = append(thumbs, thumb(loc.Path, edge).CornerRadius(edge/8).
			Shadow(ui.Shadow{Blur: 14, OffsetY: 5, Color: ui.RGBA(0, 0, 0, 45)}))
	}

	if len(thumbs) == 0 {
		thumbs = append(thumbs, muted("Noch nichts angekommen. Scanne den QR-Code mit dem Handy, um Fotos zu senden.", pick(sizeBody, sizeSubhead)).MaxLines(3).Flex(1).MinHeight(edge))
	}

	head := []gift.View{caps("EINGANG")}
	if d.unseen > 0 {
		head = append(head, ui.Badge(fmt.Sprintf("%d neu", d.unseen)).Color(blue))
	}

	head = append(head, fill(), link(pick2("Alle ansehen", "Alle"), func() { a.openLibrary(photo.ScopeInbox, "") }))

	footer := gift.View(ui.HStack(
		muted("Vom Handy und von der Kamera – gedruckt wird erst, wenn du wählst.", sizeSubhead).MaxLines(2).Flex(1),
		primary("Auswählen und drucken", func() { a.openLibrary(photo.ScopeInbox, "") }),
	).Gap(16).Align(geom.Center))
	if compact {
		footer = primary("Auswählen und drucken", func() { a.openLibrary(photo.ScopeInbox, "") })
	}

	return glassCard(
		ui.HStack(head...).Gap(10).Align(geom.Center),
		ui.HStack(thumbs...).Gap(gap),
		fill(),
		footer,
	)
}

func (a *App) printerWidget(st *states, d homeData) gift.View {
	state, color := "Bereit", greenText
	switch {
	case d.settings.Printer.TestMode():
		state, color = "Testbetrieb", orange
	case !d.printer.OK():
		state, color = "Gestört", red
	}

	capacity := max(d.settings.PaperCapacity, 1)
	frac := float64(d.settings.PaperLeft) / float64(capacity)

	detail := state + " · Citizen CZ-01"
	if p := d.printer.Problem(); p != "" && !d.settings.Printer.TestMode() {
		detail = p
	}

	return glassCard(
		caps("DRUCKER"),
		fill(),
		ui.VStack(
			ui.Text(fmt.Sprint(d.settings.PaperLeft)).FontSize(pick(sizeDisplay, sizeLargeTitle)).Font(boldFont),
			muted(fmt.Sprintf("von %d Blatt", capacity), pick(sizeSubhead, sizeFootnote)),
		).Align(geom.Center),
		ui.ProgressBar(frac).Tint(green).Frame(geom.Unbounded(), pick(8, 6)),
		ui.Text(detail).FontSize(pick(sizeSubhead, sizeCaption)).Font(boldFont).Foreground(color).MaxLines(2).Align(ui.AlignCenter),
		fill(),
		ui.HStack(fill(), link(pick2("Aufträge ansehen", "Aufträge"), func() { a.open(appJobs) }), fill()),
	).Flex(1)
}

func (a *App) phoneWidget(d homeData) gift.View {
	edge := pick(150, clamp(vh()*0.2, 64, 120))

	hint := "Kamera öffnen, Code scannen, Fotos wählen. Sie landen im Eingang – gedruckt wird erst, wenn du hier auswählst."
	if compact {
		hint = "Code scannen, Fotos wählen – sie landen im Eingang."
	}

	// Ohne Upload-Dienst gibt es keinen Code; dann steht dort, warum, als
	// Text in voller Breite statt gequetscht in einem Quadrat. Der Code liegt
	// auf einer weißen Karte, damit jede Kamera ihn auf dem Glas findet.
	var code gift.View = ui.Box().Frame(0, 0)
	if d.address.URL != "" {
		code = ui.VStack(xgift.QRCode(d.address.URL, edge-pick(24, 14))).
			Padding(pick(12, 7)).Background(white).CornerRadius(pick(20, 14))
	} else {
		hint = orDash(d.address.Problem) + " Einrichten unter Einstellungen → Handy-Upload."
	}

	return glassCard(
		caps(pick2("VOM HANDY SENDEN", "VOM HANDY")),
		ui.HStack(
			code,
			muted(hint, pick(sizeSubhead, sizeFootnote)).MaxLines(6).Flex(1),
		).Gap(gapIf(d.address.URL != "", pick(18, 10))).Align(geom.Center).Flex(1),
	).Flex(1)
}

// kioskWidget ist der Start in den Kiosk: eine bernsteinfarben getönte
// Glaskapsel oben rechts.
func (a *App) kioskWidget(st *states, d homeData) gift.View {
	name := d.settings.EventTitle
	if name == "" {
		name = "Nächste Feier"
	}

	hint := "Aktiv bis zum Neustart"

	return glassPane(pick(28, 20), ui.RGBA(40, 28, 6, 120),
		ui.Text("KIOSK-MODUS").FontSize(sizeCaption).Font(boldFont).Foreground(ui.RGB(0xFF, 0xCF, 0x73)),
		title(name, pick(sizeTitle3, sizeBody)).Foreground(white).MaxLines(1),
		ui.HStack(
			ui.Text(hint).FontSize(pick(sizeFootnote, sizeCaption)).Foreground(ui.RGBA(255, 255, 255, 190)).MaxLines(1).Flex(1),
			filled("Kiosk starten", amber, ink, func() { a.openSheet(SheetKioskStart) }),
		).Gap(12).Align(geom.Center),
	).Gap(pick(6, 3)).
		Padding(pick(20, 12)).
		Frame(pick(360, 300), geom.Unbounded())
}

// thumb ist ein quadratisches Vorschaubild eines Originals.
func thumb(path string, edge float32) ui.ImageView {
	return ui.Image(asset.File(path)).
		Fit(ui.FitCover).
		Frame(edge, edge).
		CornerRadius(edge / 12).
		Clip(true).
		Placeholder(ui.Fade(ui.ColorLabel, 0.08))
}

// gapIf ist gap, wenn es etwas zu trennen gibt, sonst 0.
func gapIf(cond bool, gap float32) float32 {
	if cond {
		return gap
	}

	return 0
}

func orDash(s string) string {
	if s == "" {
		return "–"
	}

	return s
}
