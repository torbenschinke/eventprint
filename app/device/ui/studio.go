package uidevice

import (
	"fmt"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/pkg/localerr"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// studioData sind die Fotos im Druck-Studio.
type studioData struct {
	items []photo.Location
}

// studioScreen ist das Druck-Studio: links die gewählten Fotos, in der Mitte
// die Vorschau, rechts die Gestaltung.
func (a *App) studioScreen(ctx *gift.Context, st *states) gift.View {
	ctx.Read(st.selection)

	if len(a.studio) == 0 {
		return ui.VStack(
			muted(tr(txtStudioEmpty), sizeBody),
			primary(tr(txtStudioChoose), func() { a.openLibrary(photo.ScopeAll, "") }),
		).Gap(16).Align(geom.Center).Flex(1)
	}

	res := xgift.UseResource[studioData](ctx, "items")
	res.LoadKeyed(fmt.Sprint(a.studio), func() (studioData, error) {
		locs, err := a.dev.Photos.Locate(a.dev.Subject(), a.studio...)
		return studioData{items: locs}, err
	})

	layout := ctx.Read(st.layout)
	sheets := layout.Sheets(len(a.studio)) * ctx.Read(st.copies)
	items := res.Value().items

	// Wie die Werkzeugleisten von iPadOS 26: Zurück ist eine runde
	// Glastaste, der Titel ist Text und nie Glas, und die Aktionen teilen
	// sich eine Kapsel.
	h := float32(controlHeight)
	glassIcon := func(sym ui.Symbol, label string, fg ui.Color, fn func()) gift.View {
		return ui.Button(ui.Icon(sym), fn).Variant(ui.ButtonPlain).Tint(fg).Lift(true).
			Frame(h, h).Padding(0).Label(label)
	}

	back := glassIcon(outline.ChevronLeft, tr(txtStudioBack), ui.ColorLabel, func() {
		a.selected = append([]photo.ID(nil), a.studio...)
		a.open(appLibrary)
	})
	add := glassIcon(outline.Plus, tr(txtStudioAdd), ui.ColorLabel, func() {
		a.selected = append([]photo.ID(nil), a.studio...)
		a.openLibraryKeep(photo.ScopeAll)
	})
	clearAll := glassIcon(outline.TrashBin, tr(txtStudioClear), red, func() {
		a.studio = nil
		st.selection.Set(st.selection.Get() + 1)
		a.home()
	})

	group := func(items ...gift.View) gift.View {
		return glassPane(h/2, paneTint(), ui.HStack(items...).Align(geom.Center))
	}

	header := ui.HStack(
		group(back),
		title(trv(txtStudioTitle, i18n.String("photos", trn(txtNPhotos, len(a.studio)))), pick(sizeTitle3, sizeBody)).MaxLines(1),
		fill(),
		group(add, clearAll),
	).Gap(14).Align(geom.Center).MinHeight(studioHeader())

	pad := pick(22, 10)
	// Das weichgezeichnete Foto dahinter ist der Hintergrund der App im
	// Kiosk, bis unter Statusleiste und Home-Balken; siehe studioBackdrop.
	return ui.ZStack(
		xgift.Fill(ui.VStack(
			header,
			xgift.HStretch(
				a.filmstrip(ctx, st, items),
				grow(gift.Component("preview", func(ctx *gift.Context) gift.View { return a.studioPreview(ctx, st) })),
				xgift.Fill(gift.Component("inspector", func(ctx *gift.Context) gift.View { return a.inspector(ctx, st, sheets) })).Width(inspectorWidth()),
			).Gap(pick(18, 10)).Flex(1),
		).Gap(pick(12, 8)).PaddingInsets(geom.Insets{Left: pad, Right: pad, Top: pick(4, 2), Bottom: pad})),
	).Flex(1)
}

// studioBackdrop ist der Hintergrund des Druck-Studios auf dem ganzen
// Bildschirm, wie auf dem iPad bis unter Statusleiste und Home-Balken: das
// aktive Foto, weichgezeichnet. Ohne Fotos liegt dort die Farbe des
// Kiosks.
func (a *App) studioBackdrop(ctx *gift.Context, st *states) gift.View {
	ctx.Read(st.fit)
	ctx.Read(st.selection)
	if len(a.studio) == 0 {
		return ui.Box()
	}

	res := xgift.UseResource[studioData](ctx, "items")
	res.LoadKeyed(fmt.Sprint(a.studio), func() (studioData, error) {
		locs, err := a.dev.Photos.Locate(a.dev.Subject(), a.studio...)
		return studioData{items: locs}, err
	})

	return a.stage(ctx, st, res.Value().items)
}

// stage ist der Hintergrund des Studios: das aktive Foto, weichgezeichnet
// und abgedunkelt, damit das Blatt davor das Hellste ist.
func (a *App) stage(ctx *gift.Context, st *states, items []photo.Location) gift.View {
	active := ctx.Read(st.active)
	path := ""
	if active >= 0 && active < len(items) {
		path = items[active].Path
	}

	tone := wallStage
	if !a.dark {
		tone = wallLight
	}

	res := xgift.UseResource[*xgift.MemorySource](ctx, "stage")
	res.LoadKeyed([2]any{path, tone}, func() (*xgift.MemorySource, error) { return wallpaperOf(path, tone), nil })

	if res.Value() == nil {
		return ui.Box().Background(canvas).Key("studio.stage")
	}

	return ui.Image(res.Value()).Fit(ui.FitCover).Placeholder(canvas).Key("studio.stage")
}

// clearButton ist ein Knopf ohne eigene Fläche, etwa in einer Glaskapsel.
var clearButton = ui.ButtonStyle{Background: ui.ColorClear, Border: noBorder}

// Die Maße des Druck-Studios. Die Vorschau bekommt, was Filmstreifen und
// Gestaltung übrig lassen.
func studioHeader() float32   { return pick(52, 42) }
func filmstripWidth() float32 { return pick(116, 80) }
func inspectorWidth() float32 { return pick(380, clamp(vw()*0.4, 280, 340)) }

// filmThumb ist die Kante eines Bildes im Filmstreifen: die Breite ohne den
// Innenrand und den Rahmen des aktiven Bildes.
func filmThumb() float32 { return filmstripWidth() - 2*pick(12, 8) - 2*4 }

// paperSize ist die Größe des Vorschaublattes im Verhältnis 2 : 3, so groß
// wie der Platz zwischen Filmstreifen und Gestaltung es erlaubt.
func paperSize(landscape bool) (float32, float32) {
	availW := vw() - filmstripWidth() - inspectorWidth() - 2*pick(32, 16)
	availH := vh() - pick(34, 28) - studioHeader() - pick(80, 52)

	long := min(float32(450), max(availH, 120))
	if landscape {
		long = min(float32(450), availW, availH*1.5)
	} else {
		long = min(long, availW*1.5)
	}

	short := long * 2 / 3
	if landscape {
		return long, short
	}

	return short, long
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}

// filmstrip zeigt die Fotos des Druckvorgangs; ein Tipp wählt das Foto, das
// die Vorschau zeigt.
func (a *App) filmstrip(ctx *gift.Context, st *states, items []photo.Location) gift.View {
	active := ctx.Read(st.active)

	cells := []gift.View{}
	for i, it := range items {
		img := thumb(it.Path, filmThumb()).CornerRadius(pick(14, 10))
		if i == active {
			img = img.Border(ui.Border{Width: 4, Color: blue})
		}

		clear := ui.ButtonStyle{Background: ui.ColorClear, Border: noBorder}
		cells = append(cells, ui.Button(img, func() { st.active.Set(i) }).Style(clear).HoverStyle(clear).PressedStyle(clear).
			Label(trv(txtStudioPhoto, i18n.Int("n", i+1))))
	}

	cells = append(cells, iconButton(outline.Plus, tr(txtStudioAdd), ui.ColorAccent, func() {
		a.selected = append([]photo.ID(nil), a.studio...)
		a.openLibraryKeep(photo.ScopeAll)
	}).Frame(filmThumb(), filmThumb()))

	return xgift.Fill(glassPane(pick(28, 20), paneTint(),
		ui.VScroll(ui.VStack(cells...).Gap(pick(12, 8)).Align(geom.Top).Padding(pick(12, 8))).Flex(1),
	)).Width(filmstripWidth())
}

// openLibraryKeep öffnet die Mediathek, ohne die Auswahl zu verwerfen.
func (a *App) openLibraryKeep(scope photo.Scope) {
	a.st.libScope.Set(scope)
	a.st.libSource.Set("")
	a.st.selection.Set(a.st.selection.Get() + 1)
	a.open(appLibrary)
}

// sheetPhotos liefert die Fotos des Blattes, auf dem das aktive Foto liegt.
func sheetPhotos(ids []photo.ID, layout printing.Layout, active int) []photo.ID {
	m := max(layout.Motifs(), 1)
	start := (min(max(active, 0), len(ids)-1) / m) * m
	return ids[start:min(start+m, len(ids))]
}

// studioPreview rendert das Blatt mit dem Renderer des Druckers.
func (a *App) studioPreview(ctx *gift.Context, st *states) gift.View {
	layout := ctx.Read(st.layout)
	active := ctx.Read(st.active)
	ctx.Read(st.selection)

	ids := sheetPhotos(a.studio, layout, active)
	// Die Quelle entsteht beim Laden: xgift.Memory rechnet eine Prüfsumme
	// über das ganze Blatt, und das gehört nicht in jeden Aufbau.
	res := xgift.UseResource[*xgift.MemorySource](ctx, "preview")
	res.LoadKeyed(fmt.Sprint(layout, ids), func() (*xgift.MemorySource, error) {
		return previewSource(a.dev.Printing.Preview(a.dev.Subject(), printing.PreviewCmd{Photos: ids, Layout: layout, MaxEdge: int(900)}))
	})

	landscape := false
	if res.Value() != nil && res.Loaded() {
		pw, ph := a.studioDims(ids)
		landscape = previewLandscape(layout, pw, ph)
	}

	pw, ph := paperSize(landscape)
	w, h := pw, ph

	var paper gift.View = ui.Box().Frame(w, h).Background(white)
	if src := res.Value(); src != nil {
		paper = ui.Image(src).Fit(ui.FitContain).Frame(w, h)
	}

	m := max(layout.Motifs(), 1)
	sheet := active/m + 1
	of := layout.Sheets(len(a.studio))

	label := trv(txtStudioPreview, i18n.Int("sheet", sheet), i18n.Int("of", of))
	if res.Loading() {
		label = tr(txtStudioPreviewBusy)
	}

	if res.Err() != nil {
		label = localerr.Text(res.Err(), ui.Texts())
	}

	return ui.VStack(
		fill(),
		ui.VStack(paper).Shadow(ui.Shadow{Blur: pick(48, 24), OffsetY: pick(18, 10), Color: ui.RGBA(0, 0, 0, 110)}),
		glassPill(pick(32, 28), ui.Text(label).FontSize(pick(sizeFootnote, sizeCaption)).Foreground(ui.ColorSecondaryLabel)),
		fill(),
	).Gap(pick(18, 8)).Align(geom.Center).Flex(1)
}

// previewSource macht aus einer gerenderten Vorschau eine Bildquelle, ohne
// Vorschau keine.
func previewSource(data []byte, err error) (*xgift.MemorySource, error) {
	if err != nil || len(data) == 0 {
		return nil, err
	}

	return xgift.Memory(data), nil
}

// studioDims liefert die Maße des ersten Fotos eines Blattes.
func (a *App) studioDims(ids []photo.ID) (int, int) {
	if len(ids) == 0 {
		return 0, 0
	}

	p, ok, err := a.dev.Photos.FindByID(a.dev.Subject(), ids[0])
	if err != nil || !ok {
		return 0, 0
	}

	return p.Width, p.Height
}

func previewLandscape(l printing.Layout, w, h int) bool {
	return printing.SheetLandscape(l.Normalized(), w, h)
}

// inspector ist die rechte Spalte mit Format, Design, Bild und Text.
func (a *App) inspector(ctx *gift.Context, st *states, sheets int) gift.View {
	tab := ctx.Read(st.studioTab)
	layout := ctx.Read(st.layout)
	copies := ctx.Read(st.copies)

	set := func(fn func(*printing.Layout)) {
		l := st.layout.Get()
		fn(&l)
		st.layout.Set(l)
	}

	var content gift.View
	switch tab {
	case 1:
		content = a.designTab(layout, set)
	case 2:
		content = a.imageTab(layout, set)
	case 3:
		content = a.textTab(ctx, layout, set)
	default:
		content = a.formatTab(layout, set)
	}

	sheets = layout.Sheets(len(a.studio)) * copies
	paper := 0
	if s, err := a.dev.Device.LoadSettings(a.dev.Subject()); err == nil {
		paper = s.PaperLeft
	}

	finish := 0
	if layout.Finish == printing.FinishMatte {
		finish = 1
	}

	printLabel := trn(txtStudioPrint, sheets)

	stepper := xgift.Stepper(copies, 1, printing.MaxCopies, sizeBody, st.copies.Set)
	finishes := ui.SegmentedControl(finish, []string{tr(txtStudioGlossy), tr(txtStudioMatte)}, func(i int) {
		set(func(l *printing.Layout) {
			l.Finish = printing.FinishGlossy
			if i == 1 {
				l.Finish = printing.FinishMatte
			}
		})
	}).Capsule(true).FontSize(sizeSubhead).Frame(pick(170, 130), controlHeight)

	design := glassPane(pick(30, 20), paneTint(),
		ui.SegmentedControl(tab, []string{tr(txtStudioTabFormat), tr(txtStudioTabDesign), tr(txtStudioTabImage), tr(txtStudioTabText)}, st.studioTab.Set).Capsule(true).
			FontSize(sizeSubhead).Frame(geom.Unbounded(), controlHeight).Key("tabs"),
		ui.VScroll(content).Flex(1),
	).Gap(pick(10, 6)).Padding(pick(16, 10)).Flex(1)

	// Die Druckleiste: Anzahl, Oberfläche und der Knopf, eine Glasfläche für
	// sich unter der Gestaltung. Auf kleinen Panels stecken die
	// Beschriftungen in den Bedienelementen selbst.
	var bar ui.Stack
	if compact {
		bar = glassPane(20, paneTint(),
			ui.HStack(stepper, fill(), finishes).Align(geom.Center),
			xgift.Fill(primary(printLabel, func() { a.print(st) })).Height(44),
		).Gap(8).Padding(10)
	} else {
		bar = glassPane(30, paneTint(),
			ui.HStack(stepper, fill(), finishes).Align(geom.Center),
			xgift.Fill(primary(printLabel, func() { a.print(st) })).Height(52),
			muted(trn(txtStudioPaperLeft, max(0, paper-sheets)), sizeFootnote).Align(ui.AlignCenter),
		).Gap(10).Padding(14)
	}

	return ui.VStack(design, bar).Gap(pick(14, 8))
}

// print gibt den Druckvorgang auf und zeigt den Fortschritt.
func (a *App) print(st *states) {
	batch, err := a.dev.Printing.Print(a.dev.Subject(), printing.PrintCmd{
		Photos: append([]photo.ID(nil), a.studio...),
		Layout: st.layout.Get(),
		Copies: st.copies.Get(),
	})
	if a.fail(err) {
		return
	}

	st.batch.Set(batch.ID)
	a.openSheet(SheetPrinting)
}

// choiceCard ist eine Auswahlkarte der Gestaltung.
func choiceCard(name, hint string, selected bool, fn func()) gift.View {
	border := ui.Border{Width: 2, Color: ui.ColorSeparator}
	face := ui.ColorSurface
	if !solid {
		// Auf Glas sind die Karten selbst nur ein Hauch.
		border = ui.Border{Width: 1, Color: paneEdge()}
		face = ui.Fade(ui.ColorLabel, 0.05)
	}

	if selected {
		border = ui.Border{Width: 2, Color: blue}
		face = blueWash
		if !solid {
			face = ui.Fade(blue, 0.28)
		}
	}

	style := ui.ButtonStyle{Background: face, Border: border, CornerRadius: 14}

	return ui.Button(ui.VStack(
		title(name, sizeSubhead).MaxLines(1),
		muted(hint, sizeCaption).MaxLines(1),
	).Gap(2).Align(geom.Leading), fn).
		Style(style).HoverStyle(style).
		PressedStyle(ui.ButtonStyle{Background: ui.Fade(blue, 0.15), Border: border, CornerRadius: 14}).
		Lift(true).
		PaddingInsets(geom.Insets{Left: pick(14, 10), Right: pick(14, 10), Top: pick(12, 5), Bottom: pick(12, 5)}).
		MinHeight(pick(72, 50)).
		Align(geom.Leading)
}

func (a *App) formatTab(l printing.Layout, set func(func(*printing.Layout))) gift.View {
	cards := []gift.View{}
	for _, f := range printing.Formats() {
		cards = append(cards, choiceCard(choiceName(f), choiceHint(f), l.Normalized().Format == f.ID, func() {
			set(func(l *printing.Layout) { l.Format = f.ID })
			a.st.active.Set(0)
		}))
	}

	return ui.VStack(
		muted(tr(txtStudioPaper), sizeFootnote),
		xgift.Grid(2, 10, cards...),
	).Gap(10).PaddingInsets(geom.Insets{Top: 12})
}

func (a *App) designTab(l printing.Layout, set func(func(*printing.Layout))) gift.View {
	l = l.Normalized()
	cards := []gift.View{}
	for _, d := range printing.Designs() {
		cards = append(cards, choiceCard(choiceName(d), choiceHint(d), l.Design == d.ID, func() { set(func(l *printing.Layout) { l.Design = d.ID }) }))
	}

	frames := []gift.View{body(tr(txtStudioFrameColor), sizeSubhead).Flex(1)}
	for _, f := range printing.Frames() {
		ring := ui.Border{Width: 1, Color: ui.ColorSeparator}
		if l.Frame == f.ID {
			ring = ui.Border{Width: 3, Color: blue}
		}

		face := ui.ButtonStyle{Background: parseHex(f.Hint, white), Border: ring, CornerRadius: 20}
		frames = append(frames, ui.Button(ui.Box().Frame(28, 28), func() { set(func(l *printing.Layout) { l.Frame = f.ID }) }).
			Style(face).HoverStyle(face).PressedStyle(face).Frame(controlHeight, controlHeight).Label(choiceName(f)))
	}

	rows := []gift.View{
		xgift.Grid(2, 10, cards...),
		ui.HStack(frames...).Gap(8).Align(geom.Center),
	}

	// Die Breite des Passepartouts: 1 cm ist der Rand des Kiosks, schmaler
	// wirkt ein Blatt eleganter.
	if l.Design == printing.DesignMatte {
		mats := []gift.View{body(tr(txtStudioMatWidth), sizeSubhead).Flex(1)}
		for _, m := range printing.Mats() {
			mats = append(mats, xgift.Chip(choiceName(m), l.Mat.Is(m.ID), sizeSubhead, blue, func() { set(func(l *printing.Layout) { l.Mat = m.ID }) }))
		}

		rows = append(rows, ui.HStack(mats...).Gap(8).Align(geom.Center))
	}

	return ui.VStack(append(rows,
		ui.List(
			ui.Row(tr(txtStudioDateStamp)).Subtitle(tr(txtStudioDateStampSub)).
				Accessory(ui.Toggle(l.DateStamp, func(v bool) { set(func(l *printing.Layout) { l.DateStamp = v }) })),
		),
	)...).Gap(14).PaddingInsets(geom.Insets{Top: 12})
}

func (a *App) imageTab(l printing.Layout, set func(func(*printing.Layout))) gift.View {
	l = l.Normalized()
	chips := []gift.View{}
	for _, f := range printing.Filters() {
		chips = append(chips, xgift.Chip(choiceName(f), l.Filter == f.ID, sizeSubhead, blue, func() { set(func(l *printing.Layout) { l.Filter = f.ID }) }))
	}

	return ui.VStack(
		muted(tr(txtStudioLook), sizeFootnote),
		xgift.Grid(int(pick(3, 2)), 8, chips...),
		ui.List(
			ui.Row(tr(txtStudioFaceCrop)).Subtitle(tr(txtStudioFaceCropSub)).
				Accessory(ui.Toggle(l.FaceCrop, func(v bool) { set(func(l *printing.Layout) { l.FaceCrop = v }) })),
		),
	).Gap(12).PaddingInsets(geom.Insets{Top: 12})
}

func (a *App) textTab(ctx *gift.Context, l printing.Layout, set func(func(*printing.Layout))) gift.View {
	ed := ui.Editor(ctx, "caption", l.Caption)
	l = l.Normalized()

	fonts := []gift.View{}
	for _, f := range printing.CaptionFonts() {
		fonts = append(fonts, xgift.Chip(choiceName(f), l.CaptionFont == f.ID, sizeSubhead, blue, func() { set(func(l *printing.Layout) { l.CaptionFont = f.ID }) }))
	}

	var hint string
	switch {
	case l.Format == printing.FormatPassport:
		hint = tr(txtStudioCaptionPassport)
	case l.Design == printing.DesignPolaroid:
		hint = tr(txtStudioCaptionPolaroid)
	case l.Design == printing.DesignGallery:
		hint = tr(txtStudioCaptionGallery)
	case l.Design == printing.DesignMatte:
		hint = tr(txtStudioCaptionMatte)
	default:
		hint = tr(txtStudioCaptionNone)
	}

	return ui.VStack(
		body(tr(txtStudioCaption), sizeSubhead),
		field(ui.TextField(ed).
			Placeholder(tr(txtStudioCaptionPlaceholder)).
			FontSize(sizeBody).
			OnChange(func(v string) { set(func(l *printing.Layout) { l.Caption = v }) }).
			MinHeight(controlHeight)),
		muted(hint, sizeFootnote),
		body(tr(txtStudioFont), sizeSubhead),
		ui.HScroll(fonts...).Gap(8),
		ui.Box().Frame(1, ui.OnScreenKeyboardHeight()),
	).Gap(10).PaddingInsets(geom.Insets{Top: 12})
}
