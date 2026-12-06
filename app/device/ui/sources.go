package uidevice

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/asset"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"

	"github.com/torbenschinke/eventprint/app/nas"
	"github.com/torbenschinke/eventprint/app/photo"
	"github.com/torbenschinke/eventprint/app/usb"
	"github.com/torbenschinke/eventprint/pkg/localerr"
	"github.com/torbenschinke/eventprint/pkg/xgift"
)

func usbKey(images []usb.Image) string {
	var b strings.Builder
	for _, img := range images {
		b.WriteString(img.Path)
		b.WriteByte('|')
	}

	return b.String()
}

// importBar ist die Leiste zum Übernehmen fremder Fotos.
func importBar(n int, hint string, busy bool, fn func()) gift.View {
	label := trn(txtNSelectedPhotos, n)
	action := pick2(tr(txtSrcImport), tr(txtSrcImportShort))
	if busy {
		action = tr(txtSrcImporting)
	}

	info := gift.View(ui.VStack(title(label, sizeBody), muted(hint, sizeFootnote).MaxLines(1)).Gap(2).Flex(1))
	if compact {
		info = title(trv(txtNSelectedShort, i18n.Int("n", n)), sizeSubhead).MaxLines(1).Flex(1)
	}

	return floating(ui.HStack(
		info,
		primary(action, fn).Disabled(busy),
	).Gap(12).Align(geom.Center).
		PaddingInsets(geom.Insets{Left: pick(22, 14), Right: pick(12, 8), Top: pick(10, 6), Bottom: pick(10, 6)}).
		Background(ui.ColorSurface).CornerRadius(22).
		Shadow(ui.Shadow{Blur: 30, OffsetY: 10, Color: ui.RGBA(0, 0, 0, 60)}).
		Border(ui.Border{Width: 1, Color: ui.ColorSeparator}).
		MaxWidth(680))
}

// importAsync holt Fotos im Hintergrund und öffnet danach das Druck-Studio.
func (a *App) importAsync(work func(context.Context) ([]photo.ID, error), done func()) {
	go func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		ids, err := work(c)
		xgift.Post(func() {
			done()
			a.photosChanged()
			if err != nil {
				a.fail(err)
			}

			if len(ids) > 0 {
				a.startStudio(ids)
			}
		})
	}()
}

// usbData ist der Stand der USB-Ansicht.
type usbData struct {
	drives []usb.Drive
	images []usb.Image
}

// usbBrowser zeigt die Bilder auf einem eingesteckten USB-Stick.
func (a *App) usbBrowser(ctx *gift.Context, st *states) gift.View {
	tick := ctx.Read(st.tick)
	selRev := ctx.State("usbSel", 0)
	busy := ctx.State("usbBusy", false)
	ctx.Read(selRev)

	res := xgift.UseResource[usbData](ctx, "usb")
	load := func() (usbData, error) {
		c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		var d usbData
		var err error
		if d.drives, err = a.dev.USB.Drives(a.dev.Subject(), c); err != nil || len(d.drives) == 0 {
			return d, err
		}

		d.images, err = a.dev.USB.Images(a.dev.Subject(), c, d.drives[0].Path)
		return d, err
	}

	stamp := 0
	if !res.Loaded() || len(res.Value().drives) == 0 {
		// Solange kein Stick steckt, wird regelmäßig nachgesehen: Das
		// Einstecken soll genügen, ohne dass jemand irgendwo tippt.
		stamp = tick / 2
	}

	res.LoadKeyed(stamp, load)

	d := res.Value()
	headH := pick(88, 62)
	header := func(sub string, extra ...gift.View) gift.View {
		row := []gift.View{ui.VStack(title(tr(txtLibUSB), pick(sizeTitle1, sizeTitle2)), muted(sub, pick(sizeSubhead, sizeFootnote))).Gap(2).Flex(1)}
		return ui.HStack(append(row, extra...)...).Gap(12).Align(geom.Center).
			PaddingInsets(geom.Insets{Top: pick(14, 8), Left: pick(32, 16), Right: pick(32, 16), Bottom: 8}).
			MinHeight(headH)
	}

	if len(d.drives) == 0 {
		hint := tr(txtSrcUSBNone)
		if res.Err() != nil {
			hint = humane(res.Err())
		}

		return ui.VStack(header(hint), fill()).Flex(1)
	}

	drive := d.drives[0]
	g := a.gallery("usb")
	if a.refill("usb", usbKey(d.images)) {
		meta := make([]asset.Metadata, 0, len(d.images))
		for _, img := range d.images {
			meta = append(meta, asset.Metadata{ID: asset.ID("usb:" + img.Path)})
		}

		g.SetCollection(asset.NewCollection(meta))
		g.SetSources(func(id asset.ID) asset.Source { return asset.File(strings.TrimPrefix(string(id), "usb:")) })
		xgift.ShowSelection(g, a.usbSelected)
	}

	bar := gift.View(ui.Box().Frame(1, 1))
	if n := len(a.usbSelected); n > 0 {
		bar = importBar(n, tr(txtSrcUSBCopyHint), ctx.Read(busy), func() {
			paths := append([]asset.ID(nil), a.usbSelected...)
			busy.Set(true)
			a.importAsync(func(c context.Context) ([]photo.ID, error) {
				var out []photo.ID
				for _, id := range paths {
					path := strings.TrimPrefix(string(id), "usb:")
					data, err := a.dev.USB.Read(a.dev.Subject(), c, path)
					if err != nil {
						return out, err
					}

					p, err := a.dev.Photos.Import(a.dev.Subject(), photo.ImportCmd{Name: filepath.Base(path), Source: photo.SourceUSB, Data: data})
					if err != nil {
						return out, err
					}

					out = append(out, p.ID)
				}

				return out, nil
			}, func() {
				busy.Set(false)
				a.usbSelected = nil
				selRev.Set(selRev.Get() + 1)
			})
		})
	}

	sub := drive.TitleIn(ui.Texts()) + " · " + drive.SizeTextIn(ui.Texts()) + " · " + trn(txtNImages, len(d.images))

	grid := ui.ImageGallery(g).
		Layout(brickRows(rowHeight())).
		Tile(tileStyle()).
		Overscan(400).
		PaddingInsets(geom.Insets{Top: headH, Left: pick(32, 16), Right: pick(32, 16), Bottom: pick(120, 84)}).
		OnSelect(func(id asset.ID) {
			a.usbSelected = xgift.TouchSelect(g, a.usbSelected, id)
			selRev.Set(selRev.Get() + 1)
		}).
		Flex(1)

	return ui.ZStack(
		floatingHeader(grid, header(sub, secondary(tr(txtEject), func() { a.eject(drive.Path, func() { res.Load(load) }) })), headH),
		bar,
	).Align(geom.Bottom).Flex(1)
}

// eject wirft einen Stick aus und meldet, wann man ihn ziehen darf.
func (a *App) eject(path string, done func()) {
	go func() {
		c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := a.dev.USB.Eject(a.dev.Subject(), c, path)
		xgift.Post(func() {
			if a.fail(err) {
				return
			}

			done()
			a.show(tr(txtSrcUSBEjected))
		})
	}()
}

// nasBrowser zeigt die Ordner und Fotos der eingerichteten Netzwerkfreigabe.
//
// Ordner stehen als Chips über der Galerie, darüber der Pfad zum Zurückgehen.
// Die Auswahl gilt über Ordner hinweg: Wer im Urlaubsordner drei Bilder wählt
// und dann in den nächsten Ordner wechselt, verliert sie nicht.
func (a *App) nasBrowser(ctx *gift.Context, st *states) gift.View {
	dir := ctx.State("dir", ".")
	selRev := ctx.State("nasSel", 0)
	busy := ctx.State("nasBusy", false)
	retry := ctx.State("nasRetry", 0)
	ctx.Read(selRev)

	current := ctx.Read(dir)
	s, _ := a.dev.Device.LoadSettings(a.dev.Subject())
	cfg := s.NAS.Normalized()

	res := xgift.UseResource[nas.Listing](ctx, "nas")
	res.LoadKeyed([2]any{current, ctx.Read(retry)}, func() (nas.Listing, error) {
		c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		return a.dev.NAS.Browse(a.dev.Subject(), c, current)
	})

	head := func(sub string, extra ...gift.View) gift.View {
		row := []gift.View{ui.VStack(title("NAS", pick(sizeTitle1, sizeTitle2)), muted(sub, pick(sizeSubhead, sizeFootnote)).MaxLines(2)).Gap(2).Flex(1)}
		return ui.HStack(append(row, extra...)...).Gap(12).Align(geom.Center).
			PaddingInsets(geom.Insets{Top: pick(14, 8), Left: pick(32, 16), Right: pick(32, 16), Bottom: 8})
	}

	switch {
	case !cfg.Configured():
		return ui.VStack(
			head(tr(txtSrcNASUnset)),
			ui.VStack(
				muted(tr(txtSrcNASUnsetHint), sizeBody).MaxLines(3),
				primary(tr(txtSrcNASSettings), func() { a.k.OpenPage(pageSources) }),
			).Gap(16).Padding(pick(32, 16)).Align(geom.TopLeading),
			fill(),
		).Flex(1)
	case !res.Loaded():
		return xgift.Fill(ui.VStack(head(trv(txtSrcNASOpening, i18n.String("name", cfg.TitleIn(ui.Texts())))), fill()).Background(ui.ColorSurface))
	case res.Err() != nil:
		return ui.VStack(
			head(localerr.Text(res.Err(), ui.Texts()), secondary(tr(txtSrcNASRetry), func() { retry.Set(retry.Get() + 1) })),
			fill(),
		).Flex(1)
	}

	l := res.Value()

	// Der Pfad: die Freigabe, dann jeder Ordner bis hierher.
	crumbs := []gift.View{xgift.Chip(cfg.Share, l.Dir == ".", sizeSubhead, blue, func() { dir.Set(".") })}
	if l.Dir != "." {
		parts := strings.Split(l.Dir, "/")
		for i, part := range parts {
			target := strings.Join(parts[:i+1], "/")
			crumbs = append(crumbs, muted("›", sizeBody), xgift.Chip(part, i == len(parts)-1, sizeSubhead, blue, func() { dir.Set(target) }))
		}
	}

	var folders []gift.View
	for _, f := range l.Folders {
		folders = append(folders, xgift.Chip("▸ "+f.Name, false, sizeSubhead, blue, func() { dir.Set(f.Path) }))
	}

	g := a.gallery("nas")
	if a.refill("nas", cfg.Title()+"|"+nasKey(l.Images)) {
		a.fillNAS(g, cfg, l.Images)
		xgift.ShowSelection(g, a.nasSelected)
	}

	images := trn(txtNImages, len(l.Images))
	if l.Truncated {
		images = trn(txtNImagesFirst, len(l.Images))
	}

	sub := cfg.TitleIn(ui.Texts()) + " · " + trn(txtNFolders, len(l.Folders)) + " · " + images

	bar := gift.View(ui.Box().Frame(1, 1))
	if n := len(a.nasSelected); n > 0 {
		bar = importBar(n, tr(txtSrcNASCopyHint), ctx.Read(busy), func() {
			ids := append([]asset.ID(nil), a.nasSelected...)
			busy.Set(true)
			a.importAsync(func(c context.Context) ([]photo.ID, error) {
				var out []photo.ID
				for _, id := range ids {
					p := strings.TrimPrefix(string(id), "nas:")
					data, err := a.dev.NAS.Read(a.dev.Subject(), c, p)
					if err != nil {
						return out, fmt.Errorf("%s: %w", path.Base(p), err)
					}

					ph, err := a.dev.Photos.Import(a.dev.Subject(), photo.ImportCmd{Name: path.Base(p), Source: photo.SourceNAS, Data: data})
					if err != nil {
						return out, err
					}

					out = append(out, ph.ID)
				}

				return out, nil
			}, func() {
				busy.Set(false)
				a.nasSelected = nil
				selRev.Set(selRev.Get() + 1)
			})
		})
	}

	// Titel, Pfad und Unterordner bilden die Kopfzeile, unter der das Raster
	// durchläuft; ihre Höhe ist fest, damit das Raster weiß, wo es beginnt.
	headH := pick(88, 62) + 8 + 44
	rows := []gift.View{
		ui.VStack(head(sub)).MinHeight(pick(88, 62)),
		ui.HScroll(crumbs...).Gap(6).PaddingInsets(geom.Insets{Left: pick(32, 16), Right: pick(32, 16)}).MinHeight(controlHeight),
	}

	if len(folders) > 0 {
		rows = append(rows, ui.HScroll(folders...).Gap(8).PaddingInsets(geom.Insets{Left: pick(32, 16), Right: pick(32, 16)}).MinHeight(controlHeight))
		headH += 8 + 48
	}

	if len(l.Images) == 0 {
		hint := tr(txtSrcNASNoPhotos)
		if len(l.Folders) > 0 {
			hint = tr(txtSrcNASOnlyDirs)
		}

		rows = append(rows, muted(hint, sizeBody).MaxLines(2).PaddingInsets(geom.Insets{Left: pick(32, 16), Right: pick(32, 16), Top: 24}), fill())
	} else {
		grid := ui.ImageGallery(g).
			Layout(brickRows(rowHeight())).
			Tile(tileStyle()).
			Overscan(400).
			PaddingInsets(geom.Insets{Left: pick(32, 16), Right: pick(32, 16), Top: headH + 12, Bottom: pick(120, 84)}).
			OnSelect(func(id asset.ID) {
				a.nasSelected = xgift.TouchSelect(g, a.nasSelected, id)
				selRev.Set(selRev.Get() + 1)
			}).
			Flex(1)

		return ui.ZStack(
			floatingHeader(grid, ui.VStack(rows...).Gap(8), headH),
			bar,
		).Align(geom.Bottom).Flex(1)
	}

	return ui.ZStack(
		xgift.Fill(ui.VStack(rows...).Gap(8)),
		bar,
	).Align(geom.Bottom).Flex(1)
}

// fillNAS setzt die Kacheln eines Ordners. Die Vorschau kommt über den
// Anwendungsfall, der die fertigen Vorschaubilder des NAS nimmt; die Revision
// aus Größe und Änderungszeit sorgt dafür, dass ein ersetztes Foto nicht mit
// der alten Vorschau aus dem Zwischenspeicher erscheint.
func (a *App) fillNAS(g *ui.Gallery, cfg nas.Config, images []nas.Image) {
	meta := make([]asset.Metadata, 0, len(images))
	revs := make(map[asset.ID]string, len(images))
	for _, img := range images {
		id := asset.ID("nas:" + img.Path)
		meta = append(meta, asset.Metadata{ID: id})
		revs[id] = fmt.Sprintf("%s|%d|%d", cfg.Title(), img.Size, img.ModTime.Unix())
	}

	g.SetCollection(asset.NewCollection(meta))
	g.SetSources(func(id asset.ID) asset.Source {
		p := strings.TrimPrefix(string(id), "nas:")
		return xgift.Func(string(id), revs[id], func(c context.Context) (io.ReadCloser, error) {
			data, err := a.dev.NAS.Thumbnail(a.dev.Subject(), c, p)
			if err != nil {
				return nil, err
			}

			return io.NopCloser(bytes.NewReader(data)), nil
		})
	})
}

func nasKey(images []nas.Image) string {
	var b strings.Builder
	for _, img := range images {
		b.WriteString(img.Path)
		b.WriteByte('|')
	}

	return b.String()
}
