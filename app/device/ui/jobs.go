package uidevice

import (
	"slices"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/printing"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

// jobsData ist der Stand der Aufträge.
type jobsData struct {
	jobs     []printing.Job
	thumbs   map[photo.ID]string
	printer  printing.PrinterStatus
	settings device.Settings
}

// loadJobs liest die jüngsten Aufträge, auf Wunsch nur die eines Batches.
func (a *App) loadJobs(batch printing.BatchID, limit int) (jobsData, error) {
	d := jobsData{thumbs: map[photo.ID]string{}}
	subject := a.dev.Subject()

	seq, err := a.dev.Printing.FindAllJobs(subject)
	if err != nil {
		return d, err
	}

	var ids []photo.ID
	for job, err := range seq {
		if err != nil {
			return d, err
		}

		if batch != "" && job.Batch != batch {
			continue
		}

		d.jobs = append(d.jobs, job)
		if len(job.Photos) > 0 {
			ids = append(ids, job.Photos[0])
		}

		if limit > 0 && len(d.jobs) >= limit {
			break
		}
	}

	// Ein Batch wird von vorn nach hinten gedruckt; so liest man ihn auch.
	if batch != "" {
		slices.SortFunc(d.jobs, func(x, y printing.Job) int { return x.Sheet - y.Sheet })
	}

	if locs, err := a.dev.Photos.Locate(subject, ids...); err == nil {
		for _, l := range locs {
			d.thumbs[l.Photo.ID] = l.Path
		}
	}

	d.printer, _ = a.dev.Printing.Diagnose(subject)
	if s, err := a.dev.Device.LoadSettings(subject); err == nil {
		d.settings = s
	}

	return d, nil
}

// jobsScreen zeigt Drucker und Aufträge.
func (a *App) jobsScreen(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	rev := ctx.State("rev", 0)

	res := xgift.UseResource[jobsData](ctx, "jobs")
	res.LoadKeyed([2]int{tick, ctx.Read(rev)}, func() (jobsData, error) { return a.loadJobs("", 60) })

	d := res.Value()
	refresh := func() { rev.Set(rev.Get() + 1) }

	rows := []gift.View{}
	for _, job := range d.jobs {
		rows = append(rows, a.jobRow(job, d.thumbs, refresh))
	}

	if len(rows) == 0 {
		rows = append(rows, ui.Row(tr(txtJobsEmpty)).Subtitle(tr(txtJobsEmptyDetail)))
	}

	return ui.VScroll(ui.VStack(ui.VStack(
		ui.HStack(
			iconButton(outline.Home, tr(txtHome), ui.ColorAccent, func() { a.home() }),
			title(tr(txtAppJobs), pick(sizeTitle1, sizeTitle2)).Flex(1),
		).Gap(12).Align(geom.Center),
		a.printerCard(d, refresh),
		section(tr(txtJobsSection), rows...),
	).Gap(20).Padding(pick(32, 16)).MinWidth(vw())).Align(geom.Top)).Flex(1)
}

// printerCard zeigt den Zustand des Druckers und die Handgriffe dazu.
func (a *App) printerCard(d jobsData, refresh func()) gift.View {
	state, color := tr(txtJobsPrinterReady), greenText
	detail := d.printer.Queue
	switch {
	case d.settings.Printer.TestMode():
		state, color, detail = tr(txtJobsPrinterTestMode), orange, tr(txtJobsNoPrinter)
	case !d.printer.OK():
		state, color, detail = tr(txtJobsPrinterFault), red, d.printer.ProblemIn(ui.Texts())
	}

	actions := []gift.View{
		primary(tr(txtJobsPaperLoaded), func() { a.paperChanged(refresh) }),
	}

	if !d.printer.Enabled && d.printer.Exists {
		actions = append(actions, secondary(tr(txtJobsResumePrinter), func() {
			if !a.fail(a.dev.Printing.Resume(a.dev.Subject())) {
				a.show(tr(txtJobsPrinterRuns))
				refresh()
			}
		}))
	}

	return card(
		ui.HStack(
			xgift.IconTile(outline.Printer, grey, 40),
			ui.VStack(title("Citizen CZ-01", sizeTitle3), muted(orDash(detail), sizeSubhead).MaxLines(3)).Gap(2).Flex(1),
			ui.Text(state).FontSize(sizeSubhead).Font(boldFont).Foreground(color),
		).Gap(14).Align(geom.Center),
		ui.HStack(
			body(trn(txtJobsPaperLeft, max(d.settings.PaperCapacity, 1), i18n.Int("left", d.settings.PaperLeft)), sizeSubhead).Flex(1),
			ui.HStack(actions...).Gap(10),
		).Gap(12).Align(geom.Center),
	)
}

// paperRetryWindow begrenzt, welche fehlgeschlagenen Aufträge nach einem
// Papierwechsel nachgedruckt werden. Was älter ist, gehört zu Gästen, die
// nicht mehr am Drucker warten.
const paperRetryWindow = 30 * time.Minute

// paperChanged ist der eine Handgriff nach dem Wechsel von Papier und
// Farbband: Vorrat zurücksetzen, Drucker freigeben, zurückgestellte Aufträge
// anstoßen und die Aufträge nachdrucken, die während des Wechsels
// gescheitert sind.
//
// Vorher waren das bis zu drei Knöpfe an zwei Stellen, und keiner davon
// stieß einen von CUPS zurückgestellten Auftrag an. Auf der Feier am
// 11.12.2026 führte das zu mehreren Neustarts der Box.
func (a *App) paperChanged(refresh func()) {
	subject := a.dev.Subject()

	if _, err := a.dev.Device.RefillPaper(subject); a.fail(err) {
		return
	}

	// Erst die gescheiterten Aufträge zurücknehmen und neu einreihen, dann
	// freigeben. Umgekehrt könnte CUPS einen alten Auftrag genau zwischen
	// Freigabe und Storno anfangen: ein Bild doppelt oder ein halbes Blatt.
	retried := 0
	if seq, err := a.dev.Printing.FindAllJobs(subject); err == nil {
		cutoff := time.Now().Add(-paperRetryWindow)

		var failed []printing.JobID
		for job, err := range seq {
			if err != nil || job.CreatedAt.Before(cutoff) {
				break
			}

			if job.State == printing.StateFailed && job.Reason != printing.ReasonCanceled {
				failed = append(failed, job.ID)
			}
		}

		// Die Liste ist neueste zuerst; nachgedruckt wird in der Reihenfolge,
		// in der die Gäste gewartet haben.
		slices.Reverse(failed)
		for _, id := range failed {
			if a.dev.Printing.Retry(subject, id) == nil {
				retried++
			}
		}
	}

	if a.fail(a.dev.Printing.Resume(subject)) {
		return
	}

	if retried > 0 {
		a.show(trn(txtJobsPaperRetried, retried))
	} else {
		a.show(tr(txtJobsPaperReset))
	}

	refresh()
}

func describeJob(job printing.Job) string {
	name := string(job.Layout.Format)
	for _, f := range printing.Formats() {
		if f.ID == job.Layout.Normalized().Format {
			name = choiceName(f)
		}
	}

	for _, d := range printing.Designs() {
		if d.ID == job.Layout.Normalized().Design {
			name += " · " + choiceName(d)
		}
	}

	if job.Sheets > 1 {
		name = trv(txtJobsSheetOf, i18n.Int("sheet", job.Sheet), i18n.Int("sheets", job.Sheets)) + " · " + name
	}

	return name
}

func stateColor(s printing.State) ui.Color {
	switch s {
	case printing.StateDone:
		return greenText
	case printing.StateFailed:
		return red
	case printing.StatePrinting:
		return blueText
	default:
		return ui.ColorSecondaryLabel
	}
}

// jobRow ist eine Zeile der Auftragsliste.
func (a *App) jobRow(job printing.Job, thumbs map[photo.ID]string, refresh func()) gift.View {
	var img gift.View = ui.Box().Frame(44, 44).Background(ui.ColorBackground).CornerRadius(6)
	if len(job.Photos) > 0 {
		if p, ok := thumbs[job.Photos[0]]; ok {
			img = thumb(p, 44)
		}
	}

	var action gift.View = ui.Box().Frame(1, 1)
	switch {
	case job.State == printing.StateFailed:
		action = link(tr(txtJobsRetry), func() {
			if !a.fail(a.dev.Printing.Retry(a.dev.Subject(), job.ID)) {
				refresh()
			}
		})
	case !job.State.Done():
		action = link(tr(txtCancel), func() {
			if !a.fail(a.dev.Printing.Cancel(a.dev.Subject(), job.ID)) {
				refresh()
			}
		})
	}

	created := job.CreatedAt.Local()
	sub := dayMonth(created) + " " + clock(created)
	if job.State == printing.StateFailed && job.Message != "" {
		sub += " · " + job.MessageIn(ui.Texts())
	}

	return ui.HStack(
		img,
		ui.VStack(body(describeJob(job), sizeBody).MaxLines(1), muted(sub, sizeFootnote).MaxLines(2)).Gap(2).Flex(1),
		ui.Text(jobStateName(job.State)).FontSize(sizeSubhead).Font(boldFont).Foreground(stateColor(job.State)),
		action,
	).Gap(12).Align(geom.Center).PaddingInsets(geom.Insets{Left: 14, Right: 14, Top: 6, Bottom: 6}).MinHeight(58)
}

// printingSheet zeigt den Fortschritt eines Druckvorgangs.
//
// Er ist ein Hinweis und kein Warten: Wegtippen lässt den Druck weiterlaufen.
// Bleibt ein Blatt am Papier hängen, sagt er, was zu tun ist, und bietet das
// Weiterdrucken direkt an – ohne Umweg über die Auftragsliste.
func (a *App) printingSheet(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	batch := ctx.Read(st.batch)
	rev := ctx.State("rev", 0)

	res := xgift.UseResource[jobsData](ctx, "batch")
	res.LoadKeyed([3]any{batch, tick, ctx.Read(rev)}, func() (jobsData, error) { return a.loadJobs(batch, 0) })
	d := res.Value()

	done, failed, open := 0, 0, 0
	var current printing.Job
	for _, j := range d.jobs {
		switch {
		case j.State == printing.StateDone:
			done++
		case j.State == printing.StateFailed:
			failed++
		default:
			open++
			if current.ID == "" || j.State == printing.StatePrinting {
				current = j
			}
		}
	}

	total := max(len(d.jobs), 1)
	head, sub := tr(txtJobsBatchPrinting), trv(txtJobsSheetOf, i18n.Int("sheet", min(done+1, total)), i18n.Int("sheets", total))
	switch {
	case open == 0 && failed == 0 && res.Loaded():
		head, sub = tr(txtJobsBatchDone), trn(txtJobsBatchSheets, done)
	case failed > 0 && open == 0:
		head, sub = tr(txtJobsBatchIncomplete), trn(txtJobsBatchMissing, total, i18n.Int("failed", failed))
	}

	var preview gift.View = ui.Box().Frame(128, 192).Background(ui.ColorBackground)
	if current.ID == "" && len(d.jobs) > 0 {
		current = d.jobs[len(d.jobs)-1]
	}

	if current.ID != "" && len(current.Photos) > 0 {
		if p, ok := d.thumbs[current.Photos[0]]; ok {
			preview = thumb(p, 128)
		}
	}

	problem := ""
	if !d.printer.OK() && !d.settings.Printer.TestMode() {
		problem = d.printer.ProblemIn(ui.Texts())
	}

	rows := []gift.View{}
	for _, j := range d.jobs {
		rows = append(rows, a.jobRow(j, d.thumbs, func() { rev.Set(rev.Get() + 1) }))
	}

	actions := []gift.View{}
	if open > 0 {
		actions = append(actions, tinted(tr(txtCancel), red, func() {
			var ids []printing.JobID
			for _, j := range d.jobs {
				if !j.State.Done() {
					ids = append(ids, j.ID)
				}
			}

			if !a.fail(a.dev.Printing.Cancel(a.dev.Subject(), ids...)) {
				rev.Set(rev.Get() + 1)
			}
		}))
	}

	if problem != "" || failed > 0 {
		actions = append(actions, secondary(tr(txtJobsBatchContinue), func() {
			subject := a.dev.Subject()
			_ = a.dev.Printing.Resume(subject)
			for _, j := range d.jobs {
				if j.State == printing.StateFailed && j.Reason != printing.ReasonCanceled {
					if a.fail(a.dev.Printing.Retry(subject, j.ID)) {
						return
					}
				}
			}

			rev.Set(rev.Get() + 1)
		}))
	}

	actions = append(actions, primary(tr(txtDone), func() { a.dismissSheet() }).Flex(1))

	children := []gift.View{
		ui.HStack(
			preview,
			ui.VStack(
				title(head, sizeTitle1),
				body(sub, sizeBody),
				ui.ProgressBar(float64(done)/float64(total)).Tint(green).Frame(geom.Unbounded(), 8),
				muted(tr(txtJobsBatchHint), sizeSubhead).MaxLines(3),
			).Gap(10).Flex(1),
		).Gap(24),
	}

	if problem != "" {
		children = append(children, ui.HStack(
			ui.Icon(outline.ExclamationCircle).Size(24).Foreground(orange),
			body(trv(txtJobsBatchProblem, i18n.String("problem", problem)), sizeSubhead).MaxLines(4).Flex(1),
		).Gap(12).Padding(14).Background(notice).CornerRadius(14))
	}

	children = append(children,
		ui.VScroll(ui.VStack(rows...)).MaxHeight(220).Background(ui.ColorBackground).CornerRadius(14),
		ui.HStack(actions...).Gap(12),
	)

	return ui.VStack(children...).Gap(18).Padding(28).Frame(640, geom.Unbounded()).
		Background(ui.ColorSurface).CornerRadius(28)
}
