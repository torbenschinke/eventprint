package uidevice

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/asset"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/ui"

	"github.com/torbenschinke/eventprint/app/device"
	cfgdevice "github.com/torbenschinke/eventprint/app/device/cfg"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/pkg/localerr"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// Die Apps im Dock, in dieser Reihenfolge, und die Feier, die nicht im Dock
// steht: Sie läuft im geführten Zugriff des Kiosks.
const (
	appLibrary = iota
	appStudio
	appJobs
	appParty
)

// Die Seiten von eventprint in den Einstellungen des Kiosks.
const (
	pagePrinter = iota
	pageUpload
	pageSources
	pageParty
	pageStorage
)

// Sheet ist ein Dialog über dem ganzen Bildschirm.
type Sheet int

const (
	SheetNone Sheet = iota
	SheetKioskStart
	SheetPrinting
	SheetOperator
	SheetKioskPrint
	SheetExport
	SheetConfirmDelete
	SheetDeleteAll
)

// App ist die Oberfläche: Home-Bildschirm, Apps, Einstellungsseiten und
// Dialoge im Rahmen des Kiosks von gift. Ihre Felder gehören dem UI-Thread.
type App struct {
	dev *cfgdevice.Device
	k   *kiosk.Kiosk

	// selected ist die Auswahl in der Mediathek, studio die Fotos im
	// Druck-Studio. Beides sind Listen und damit keine gift-Zustände; eine
	// Änderung meldet st.selection.
	selected []photo.ID
	studio   []photo.ID

	// nasSelected und usbSelected sind die Auswahl in fremden Quellen, deren
	// Bilder noch nicht auf der Box liegen.
	nasSelected []asset.ID
	usbSelected []asset.ID

	// exportEvent und exportAll wählen aus, was auf den USB-Stick geht; ohne
	// beides die Auswahl der Mediathek.
	exportEvent photo.EventID
	exportAll   bool

	// kioskOpened ist der Zeitpunkt der letzten Berührung in der
	// Druckauswahl des Kiosks.
	kioskOpened time.Time

	galleries map[string]*ui.Gallery
	filled    map[string]any

	tickOnce, resumeOnce sync.Once
	st                   *states

	// dark ist das Erscheinungsbild, in dem zuletzt aufgebaut wurde.
	dark bool
}

// states sind die Zustände, die mehrere Bildschirme lesen. Sie entstehen in
// der Wurzel des Kiosks und werden als Zeiger weitergereicht, damit jeder
// Bildschirm nur die abonniert, die er wirklich liest.
type states struct {
	tick      *gift.State[int]
	mode      *gift.State[int]
	sheet     *gift.State[Sheet]
	message   *gift.State[string]
	selection *gift.State[int]
	photos    *gift.State[int]

	libScope  *gift.State[photo.Scope]
	libEvent  *gift.State[photo.EventID]
	libSource *gift.State[string]

	layout    *gift.State[printing.Layout]
	copies    *gift.State[int]
	active    *gift.State[int]
	studioTab *gift.State[int]

	batch *gift.State[printing.BatchID]

	kioskPhoto    *gift.State[photo.ID]
	kioskTemplate *gift.State[printing.TemplateID]
	kioskCopies   *gift.State[int]

	// fit zählt die Wechsel der Bemessung und des Erscheinungsbildes; wer
	// Größen in Bildschirmpunkten rechnet, liest ihn und baut neu auf.
	fit *gift.State[int]
}

// New erzeugt die Oberfläche über dem verdrahteten Gerät.
func New(dev *cfgdevice.Device) *App {
	return &App{
		dev:       dev,
		galleries: map[string]*ui.Gallery{},
	}
}

// Kiosk ergänzt cfg um alles, was eventprint im Kiosk zeigt: den
// Home-Bildschirm, die Apps, die Statusleiste, das Kontrollzentrum, die
// Seiten der Einstellungen und die Dialoge.
//
// Die Titel bekommt der Kiosk nur hier, einmal. Sie sind deshalb Griffe auf
// die Texte (siehe text_app.go), die der Kiosk bei jedem Aufbau in der
// Sprache des Geräts nachschlägt, und keine fertigen Wörter.
func (a *App) Kiosk(cfg kiosk.Config) kiosk.Config {
	cfg.Home = func(ctx *gift.Context, k *kiosk.Kiosk) gift.View { return a.homeScreen(ctx, a.st) }
	cfg.Wallpaper = func(ctx *gift.Context, k *kiosk.Kiosk) gift.View { return a.wallpaper(ctx, a.st) }
	cfg.Apps = []kiosk.App{
		appLibrary: {Title: txtAppPhotos.String(), Icon: outline.Image, Tint: ui.RGB(0xE8, 0x59, 0x0C), View: a.appView(ui.ColorSurface, a.library)},
		appStudio: {Title: txtAppPrint.String(), Icon: outline.Printer, Tint: blue, View: a.appView(ui.ColorClear, a.studioScreen),
			Backdrop: func(ctx *gift.Context, k *kiosk.Kiosk) gift.View { return a.studioBackdrop(ctx, a.st) }},
		appJobs:  {Title: txtAppJobs.String(), Icon: outline.List, Tint: green, View: a.appView(ui.ColorBackground, a.jobsScreen)},
		appParty: {Title: txtAppParty.String(), Hidden: true, Dark: true, View: a.appView(kioskBg, a.partyScreen)},
	}
	cfg.Status = a.statusItems
	cfg.Controls = []kiosk.Control{
		{Title: txtAppStartParty.String(), Icon: outline.WandMagicSparkles, Tint: pink, Action: func(k *kiosk.Kiosk) {
			k.ShowControlCenter(false)
			a.openSheet(SheetKioskStart)
		}},
		// Im geführten Zugriff, hinter der Betreuer-PIN: Papier, Aufträge
		// und USB-Stick, ohne die Feier zu beenden.
		{Title: txtAppOperator.String(), Icon: outline.Users, Tint: amber, Guided: true, Action: func(*kiosk.Kiosk) {
			a.openSheet(SheetOperator)
		}},
	}
	cfg.Pages = []kiosk.Page{
		pagePrinter: {Title: txtAppPagePrinter.String(), Icon: outline.Printer, Tint: grey, View: a.page(a.printerSettings)},
		pageUpload:  {Title: txtAppPageUpload.String(), Icon: outline.MobilePhone, Tint: green, View: a.page(a.uploadSettings)},
		pageSources: {Title: txtAppPageSources.String(), Icon: outline.CloudArrowUp, Tint: purple, View: a.page(a.sourceSettings)},
		pageParty:   {Title: txtAppPageParty.String(), Icon: outline.WandMagicSparkles, Tint: pink, View: a.page(a.kioskSettings)},
		pageStorage: {Title: txtAppPageStorage.String(), Icon: outline.ArchiveArrowDown, Tint: grey, View: a.page(func(ctx *gift.Context, st *states, s device.Settings, _ func(func(*device.Settings))) gift.View {
			return a.storageSettings(ctx, st, s)
		})},
	}
	cfg.Root = a.root
	cfg.Overlay = a.overlay
	cfg.Theme = a.theme

	return cfg
}

// appView ist eine App auf ihrer eigenen Fläche.
func (a *App) appView(bg ui.Color, view func(ctx *gift.Context, st *states) gift.View) func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	return func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
		ctx.Read(a.st.fit)
		return ui.VStack(grow(view(ctx, a.st))).Background(bg)
	}
}

// root legt die gemeinsamen Zustände an. Der Kiosk ruft es bei jedem Aufbau
// seiner Wurzel; die Zustände entstehen nur beim ersten.
func (a *App) root(ctx *gift.Context, k *kiosk.Kiosk) {
	a.k = k
	a.st = &states{
		tick:          ctx.State("tick", 0),
		mode:          ctx.State("mode", 0),
		sheet:         ctx.State("sheet", SheetNone),
		message:       ctx.State("message", ""),
		selection:     ctx.State("selection", 0),
		photos:        ctx.State("photos", 0),
		libScope:      ctx.State("libScope", photo.ScopeInbox),
		libEvent:      ctx.State("libEvent", photo.EventID("")),
		libSource:     ctx.State("libSource", ""),
		layout:        ctx.State("layout", printing.DefaultLayout()),
		copies:        ctx.State("copies", 1),
		active:        ctx.State("active", 0),
		studioTab:     ctx.State("studioTab", 0),
		batch:         ctx.State("batch", printing.BatchID("")),
		kioskPhoto:    ctx.State("kioskPhoto", photo.ID("")),
		kioskTemplate: ctx.State("kioskTemplate", printing.TemplatePolaroid),
		kioskCopies:   ctx.State("kioskCopies", 1),
		fit:           ctx.State("fit", 0),
	}
	a.startTicker(a.st)

	// Läuft die Feier noch, weil nur das Programm neu gestartet ist und
	// nicht die Box, geht es gleich in den geführten Zugriff.
	a.resumeOnce.Do(func() { xgift.Post(a.resumeParty) })
}

// overlay ist die Ebene von eventprint über dem ganzen Bildschirm: der
// Dialog, falls einer offen ist, und der letzte Hinweis.
func (a *App) overlay(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	st := a.st
	ctx.Read(st.sheet)
	ctx.Read(st.fit)

	return ui.Modal(
		ui.ZStack(xgift.Fill(ui.Box()), gift.Component("toast", func(ctx *gift.Context) gift.View { return a.toast(ctx, st) })).Align(geom.Bottom),
		gift.Component("sheet", func(ctx *gift.Context) gift.View { return a.sheetView(ctx, st) }),
	).
		Presented(st.sheet.Get() != SheetNone).
		OnDismiss(func() { a.dismissSheet() }).
		// Abdunkeln statt aufhellen, auch im dunklen Erscheinungsbild.
		Scrim(ui.RGBA(0, 0, 0, 110))
}

// Fit bemisst die Oberfläche für die Fläche des Fensters in logischen
// Punkten. Die Anwendung ruft es in jedem Takt; nur eine tatsächliche
// Änderung baut neu auf: wenn das Vollbild steht und wenn die Skalierung in
// den Einstellungen des Kiosks geändert wird.
func (a *App) Fit(v geom.Size) {
	// Ein minimiertes Fenster hat keine Fläche. Das ist keine neue
	// Bemessung: Ohne diese Ausnahme baute die Oberfläche beim Minimieren
	// und beim Wiederherstellen alles neu auf, und Mediathek und Studio
	// luden jedes Vorschaubild noch einmal.
	if v.W <= 0 || v.H <= 0 {
		return
	}

	c := isCompact(v)
	if c == compact && v == viewport {
		return
	}

	compact, viewport = c, v
	slog.Info("display", "viewport", fmt.Sprintf("%vx%v", v.W, v.H), "compact", c)
	a.rebuild()
}

// rebuild baut alles neu auf, was Größen in Bildschirmpunkten rechnet:
// Galerien und ihre Füllung hängen an Kachelgrößen.
func (a *App) rebuild() {
	if a.st == nil {
		return
	}

	a.galleries = map[string]*ui.Gallery{}
	a.filled = map[string]any{}
	a.st.fit.Set(a.st.fit.Get() + 1)
}

// theme ist das Erscheinungsbild, das der Kiosk für hell oder dunkel
// einsetzt. Die Feier ist immer dunkel und in ihrer Farbe: Feiern sind
// abends, und ein heller Bildschirm blendet im gedämpften Licht. Glas und
// "Transparenz reduzieren" kommen aus den Einstellungen des Kiosks.
func (a *App) theme(k *kiosk.Kiosk, dark bool) ui.Theme {
	look := k.Appearance(nil)
	solid, tint = look.ReduceTransparency, look.Glass

	if _, party := k.GuidedApp(); party {
		a.dark = true
		setPalette(true)
		a.rebuild()

		p, _ := a.dev.Device.CurrentKiosk(a.dev.Subject())
		return kioskTheme(parseHex(p.Accent, amber))
	}

	a.dark = dark
	setPalette(dark)
	a.rebuild()

	return homeTheme(dark)
}

// startTicker lässt die Uhr gehen. Bildschirme mit laufenden Vorgängen –
// Druckfortschritt, neue Fotos im Eingang, Uhrzeit – lesen den Takt und
// frischen sich damit auf, ohne dass jemand tippt.
func (a *App) startTicker(st *states) {
	a.tickOnce.Do(func() {
		go func() {
			t := time.NewTicker(2 * time.Second)
			defer t.Stop()
			for range t.C {
				xgift.Post(func() { st.tick.Set(st.tick.Get() + 1) })
			}
		}()
	})
}

// modeChanged räumt nach einem Wechsel der Betriebsart auf: Auswahl,
// Galerien und Dialoge gehören zur alten.
func (a *App) modeChanged() {
	a.selected, a.studio, a.nasSelected, a.usbSelected = nil, nil, nil, nil
	a.galleries = map[string]*ui.Gallery{}
	a.filled = map[string]any{}
	a.st.sheet.Set(SheetNone)
	a.st.mode.Set(a.st.mode.Get() + 1)
}

// open bringt eine App nach vorn, home zeigt den Home-Bildschirm.
func (a *App) open(app int) { a.k.Open(app) }
func (a *App) home()        { a.k.Home() }

// show zeigt einen Hinweis am unteren Rand.
func (a *App) show(msg string) {
	a.st.message.Set(msg)
}

// fail zeigt einen Fehler, falls es einen gibt, und meldet, ob es einen gab.
func (a *App) fail(err error) bool {
	if err == nil {
		return false
	}

	slog.Error("ui action failed", "err", err)
	a.show(localerr.Text(err, ui.Texts()))

	return true
}

func (a *App) openSheet(s Sheet) { a.st.sheet.Set(s) }

func (a *App) dismissSheet() {
	// Der Druckfortschritt ist ein Hinweis, kein Vorgang: Wegtippen lässt
	// den Druck weiterlaufen.
	a.st.sheet.Set(SheetNone)
}

// toast zeigt den letzten Hinweis, bis jemand ihn wegtippt.
func (a *App) toast(ctx *gift.Context, st *states) gift.View {
	msg := ctx.Read(st.message)
	if msg == "" {
		return ui.Box().Frame(1, 1)
	}

	return floating(ui.Button(
		ui.HStack(
			ui.Text(msg).FontSize(sizeSubhead).Foreground(white).MaxLines(3).Flex(1),
			ui.Text(tr(txtAppOK)).FontSize(sizeSubhead).Font(boldFont).Foreground(amber),
		).Gap(16).Align(geom.Center),
		func() { st.message.Set("") },
	).
		Style(ui.ButtonStyle{Background: ui.RGBA(0x1C, 0x1C, 0x1E, 0xF0), CornerRadius: 16}).
		HoverStyle(ui.ButtonStyle{Background: ui.RGBA(0x1C, 0x1C, 0x1E, 0xF0), CornerRadius: 16}).
		PaddingInsets(geom.Insets{Top: 14, Bottom: 14, Left: 20, Right: 20}).
		MaxWidth(720))
}

// parseHex liest eine Farbe #RRGGBB, im Zweifel die Vorgabe.
func parseHex(s string, fallback ui.Color) ui.Color {
	if len(s) != 7 || s[0] != '#' {
		return fallback
	}

	v := func(i int) (uint8, bool) {
		var n uint8
		for _, c := range s[i : i+2] {
			n <<= 4
			switch {
			case c >= '0' && c <= '9':
				n |= uint8(c - '0')
			case c >= 'a' && c <= 'f':
				n |= uint8(c-'a') + 10
			case c >= 'A' && c <= 'F':
				n |= uint8(c-'A') + 10
			default:
				return 0, false
			}
		}

		return n, true
	}

	r, ok1 := v(1)
	g, ok2 := v(3)
	b, ok3 := v(5)
	if !ok1 || !ok2 || !ok3 {
		return fallback
	}

	return ui.RGB(r, g, b)
}
