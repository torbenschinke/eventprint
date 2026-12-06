package uidevice

import (
	"context"
	"strings"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/usb"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// sheetCard ist die Fläche eines Dialogs.
//
// Sie ist nie breiter als der Bildschirm, und ihr Inhalt scrollt, wenn er
// nicht in die Höhe passt. Das letzte Kind – die Knopfzeile – bleibt dabei
// stehen: Ein Dialog, dessen Knöpfe unter dem Rand liegen, lässt sich auf
// einem kleinen Panel sonst nicht mehr schließen.
func sheetCard(width float32, children ...gift.View) gift.View {
	pad, gap := pick(28, 16), pick(16, 10)
	width = min(width, vw()-24)

	if len(children) < 2 {
		return ui.VStack(children...).Gap(gap).Padding(pad).Frame(width, geom.Unbounded()).
			Background(ui.ColorSurface).CornerRadius(pick(28, 20))
	}

	head, foot := children[:len(children)-1], children[len(children)-1]
	room := vh() - 24 - 2*pad - gap - pick(64, 52)

	return ui.VStack(
		ui.VScroll(ui.VStack(head...).Gap(gap)).MaxHeight(room),
		foot,
	).Gap(gap).Padding(pad).Frame(width, geom.Unbounded()).
		Background(ui.ColorSurface).CornerRadius(pick(28, 20))
}

// sheetView zeigt den aktuellen Dialog.
func (a *App) sheetView(ctx *gift.Context, st *states) gift.View {
	switch ctx.Read(st.sheet) {
	case SheetKioskStart:
		return gift.Component("kioskstart", func(ctx *gift.Context) gift.View { return a.kioskStartSheet(ctx, st) })
	case SheetPrinting:
		return gift.Component("printing", func(ctx *gift.Context) gift.View { return a.printingSheet(ctx, st) })
	case SheetExport:
		return gift.Component("export", func(ctx *gift.Context) gift.View { return a.exportSheet(ctx, st) })
	case SheetConfirmDelete:
		return a.deleteSheet(st)
	case SheetDeleteAll:
		return a.deleteAllSheet(st)
	case SheetOperator:
		return gift.Component("operator", func(ctx *gift.Context) gift.View { return a.operatorSheet(ctx, st) })
	case SheetKioskPrint:
		return gift.Component("kioskprint", func(ctx *gift.Context) gift.View { return a.kioskPrintSheet(ctx, st) })
	default:
		return ui.Box().Frame(1, 1)
	}
}

// kioskStartSheet prüft vor dem Start, ob das Gerät bereit ist.
func (a *App) kioskStartSheet(ctx *gift.Context, st *states) gift.View {
	res := xgift.UseResource[device.Report](ctx, "preflight")
	res.LoadOnce(func() (device.Report, error) {
		c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		return a.dev.Device.Preflight(a.dev.Subject(), c)
	})

	s, _ := a.dev.Device.LoadSettings(a.dev.Subject())
	name := s.EventTitle
	if name == "" {
		name = tr(txtKioskDefaultTitle)
	}

	rows := []gift.View{}
	for _, c := range res.Value().Checks {
		sym, color := outline.CheckCircle, green
		switch c.Level {
		case device.LevelWarning:
			sym, color = outline.ExclamationCircle, orange
		case device.LevelError:
			sym, color = outline.CloseCircle, red
		}

		rows = append(rows, ui.HStack(
			ui.Icon(sym).Size(pick(26, 22)).Foreground(color),
			ui.VStack(title(c.TitleIn(ui.Texts()), pick(sizeBody, sizeSubhead)), muted(c.DetailIn(ui.Texts()), sizeFootnote).MaxLines(2)).Gap(2).Flex(1),
		).Gap(12).Align(geom.Center).PaddingInsets(geom.Insets{Left: 14, Right: 14, Top: pick(8, 5), Bottom: pick(8, 5)}))
	}

	if !res.Loaded() {
		rows = append(rows, muted(tr(txtKioskChecking), sizeSubhead).Padding(14))
	}

	label := tr(txtKioskStart)
	if res.Value().Blocking() {
		label = tr(txtKioskStartAnyway)
	}

	return sheetCard(600,
		ui.HStack(
			xgift.IconTile(outline.WandMagicSparkles, pink, pick(52, 40)),
			ui.VStack(title(tr(txtKioskStartTitle), pick(sizeTitle2, sizeTitle3)), body(name, sizeSubhead)).Gap(2),
		).Gap(14).Align(geom.Center),
		ui.VStack(rows...).Background(ui.ColorBackground).CornerRadius(14),
		ui.HStack(
			ui.Icon(outline.InfoCircle).Size(22).Foreground(orange),
			body(tr(txtKioskStartNotice), sizeSubhead).MaxLines(4).Flex(1),
		).Gap(12).Padding(14).Background(notice).CornerRadius(14),
		ui.HStack(
			secondary(tr(txtCancel), func() { a.dismissSheet() }).Flex(1),
			primary(label, func() {
				if _, err := a.dev.Device.StartKiosk(a.dev.Subject(), device.StartKioskCmd{Title: name}); a.fail(err) {
					return
				}

				a.startParty()
			}).Flex(1),
		).Gap(12),
	)
}

// deleteAllSheet bestätigt das Löschen aller Bilder, um die Box zu
// verleihen.
func (a *App) deleteAllSheet(st *states) gift.View {
	return sheetCard(480,
		title(tr(txtDeleteAllTitle), sizeTitle2),
		body(tr(txtDeleteAllBody), sizeBody).MaxLines(5),
		ui.HStack(
			secondary(tr(txtCancel), func() { a.dismissSheet() }).Flex(1),
			filled(tr(txtDeleteAll), red, white, func() {
				n, err := a.dev.DeleteAllPictures(a.dev.Subject())
				if a.fail(err) {
					return
				}

				a.clearSelection()
				a.photosChanged()
				a.dismissSheet()
				a.show(trn(txtNPhotosDeleted, n))
			}).Key("delete-all.confirm").Flex(1),
		).Gap(12),
	)
}

// deleteSheet bestätigt das endgültige Löschen.
func (a *App) deleteSheet(st *states) gift.View {
	n := len(a.selected)

	return sheetCard(480,
		title(trn(txtDeleteNPhotos, n), sizeTitle2),
		body(tr(txtDeleteBody), sizeBody).MaxLines(3),
		ui.HStack(
			secondary(tr(txtCancel), func() { a.dismissSheet() }).Flex(1),
			filled(tr(txtDelete), red, white, func() {
				if a.fail(a.dev.Photos.Delete(a.dev.Subject(), a.selected...)) {
					return
				}

				a.clearSelection()
				a.photosChanged()
				a.dismissSheet()
			}).Flex(1),
		).Gap(12),
	)
}

// exportPlan ist das, was auf den Stick soll.
type exportPlan struct {
	folder string
	files  []usb.File
	drives []usb.Drive
}

// exportSheet kopiert Fotos auf einen USB-Stick.
func (a *App) exportSheet(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	progress := ctx.State("progress", "")
	report := ctx.State("report", "")
	busy := ctx.State("busy", false)

	res := xgift.UseResource[exportPlan](ctx, "plan")
	stamp := 0
	if len(res.Value().drives) == 0 {
		stamp = tick
	}

	// Die Namen der Ordner stehen in der Sprache, die das Gerät jetzt spricht.
	all, selection := tr(txtExportFolderAll), tr(txtExportFolderSelection)
	res.LoadKeyed(stamp, func() (exportPlan, error) { return a.planExport(all, selection) })
	plan := res.Value()

	var status gift.View
	switch {
	case ctx.Read(report) != "":
		status = body(report.Get(), sizeBody).MaxLines(4)
	case ctx.Read(progress) != "":
		status = ui.VStack(body(progress.Get(), sizeBody), ui.ProgressBar(0).Indeterminate().Frame(geom.Unbounded(), 6)).Gap(8)
	case res.Err() != nil:
		status = body(humane(res.Err()), sizeBody).Foreground(red).MaxLines(3)
	case len(plan.drives) == 0:
		status = ui.HStack(
			ui.Icon(outline.ArchiveArrowDown).Size(28).Foreground(ui.ColorSecondaryLabel),
			body(tr(txtExportPlugIn), sizeBody).MaxLines(2).Flex(1),
		).Gap(12).Align(geom.Center)
	default:
		d := plan.drives[0]
		status = ui.HStack(
			ui.Icon(outline.ArchiveArrowDown).Size(28).Foreground(green),
			ui.VStack(title(d.TitleIn(ui.Texts()), sizeBody), muted(d.SizeTextIn(ui.Texts())+" · "+d.FSType, sizeFootnote)).Gap(2).Flex(1),
		).Gap(12).Align(geom.Center)
	}

	actions := []gift.View{secondary(tr(txtClose), func() { a.dismissSheet() }).Flex(1)}
	if len(plan.drives) > 0 && report.Get() == "" {
		actions = append(actions, primary(trn(txtExportCopyN, len(plan.files)), func() {
			busy.Set(true)
			progress.Set(tr(txtExportCopying))
			drive := plan.drives[0].Path
			go func() {
				c, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
				defer cancel()

				rep, err := a.dev.USB.Export(a.dev.Subject(), c, usb.ExportCmd{Drive: drive, Folder: plan.folder, Files: plan.files}, func(done, total int) {
					xgift.Post(func() {
						progress.Set(trv(txtExportProgress, i18n.Int("done", done), i18n.Int("total", total)))
					})
				})
				xgift.Post(func() {
					busy.Set(false)
					progress.Set("")
					if a.fail(err) {
						return
					}

					report.Set(trn(txtExportReport, rep.Copied, i18n.Int("skipped", rep.Skipped), i18n.String("folder", plan.folder)))
				})
			}()
		}).Disabled(ctx.Read(busy) || len(plan.files) == 0).Flex(1))
	}

	if report.Get() != "" && len(plan.drives) > 0 {
		actions = append(actions, primary(tr(txtEject), func() {
			a.eject(plan.drives[0].Path, func() { a.dismissSheet() })
		}).Flex(1))
	}

	return sheetCard(600,
		title(tr(txtExportTitle), sizeTitle2),
		muted(trn(txtExportSummary, len(plan.files), i18n.String("folder", plan.folder)), sizeSubhead).MaxLines(2),
		ui.VStack(status).Padding(16).Background(ui.ColorBackground).CornerRadius(14),
		ui.HStack(actions...).Gap(12),
	)
}

// planExport stellt Dateien und Zielordner zusammen. all und selection sind
// die Namen der Ordner für alle Fotos und für eine Auswahl, hinter dem Datum.
func (a *App) planExport(all, selection string) (exportPlan, error) {
	subject := a.dev.Subject()
	var plan exportPlan

	var ids []photo.ID
	name := selection
	switch {
	case a.exportEvent != "":
		list, err := a.dev.Photos.FindAll(subject, photo.Query{Scope: photo.ScopeEvent, Event: a.exportEvent})
		if err != nil {
			return plan, err
		}

		for _, p := range list {
			ids = append(ids, p.ID)
		}

		name = string(a.exportEvent)
		if s, err := a.dev.Device.LoadSettings(subject); err == nil {
			if e, ok := s.Event(a.exportEvent); ok {
				name = e.StartedAt.Local().Format("2006-01-02") + " " + e.Title
			}
		}
	case a.exportAll:
		list, err := a.dev.Photos.FindAll(subject, photo.Query{Scope: photo.ScopeAll})
		if err != nil {
			return plan, err
		}

		for _, p := range list {
			ids = append(ids, p.ID)
		}

		name = time.Now().Format("2006-01-02") + " " + all
	default:
		ids = append(ids, a.selected...)
		name = time.Now().Format("2006-01-02 15-04") + " " + selection
	}

	locs, err := a.dev.Photos.Locate(subject, ids...)
	if err != nil {
		return plan, err
	}

	for _, l := range locs {
		plan.files = append(plan.files, usb.File{Name: l.ExportName, Path: l.Path})
	}

	plan.folder = "eventprint/" + strings.TrimSpace(name)

	c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	plan.drives, err = a.dev.USB.Drives(subject, c)

	return plan, err
}
