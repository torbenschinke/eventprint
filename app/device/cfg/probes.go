package cfgdevice

import (
	"context"

	"github.com/worldiety/i18n"
	"go.wdy.de/nago/application/permission"

	"github.com/torbenschinke/eventprint/app/camera"
	"github.com/torbenschinke/eventprint/app/device"
	"github.com/torbenschinke/eventprint/app/relay"
	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// probes sind die Prüfungen vor dem Kiosk-Start. Titel und Detail sind
// Texte aus text.go, damit die Oberfläche sie in ihrer Sprache zeigt.
func probes(d *Device, poller *relay.Poller, load func() device.Settings) []device.Probe {
	return []device.Probe{
		func(ctx context.Context, s device.Settings) device.Check {
			if s.Printer.TestMode() {
				return device.NewCheck(device.LevelError, probeNoPrinter, probeNoPrinterDetail)
			}

			st, err := d.Printing.Diagnose(permission.SU())
			if err != nil {
				return device.NewCheck(device.LevelError, probePrinterUnknown, 0).
					WithDetailIn(func(b *i18n.Bundle) string { return localerr.Text(err, b) })
			}

			if !st.OK() {
				return device.NewCheck(device.LevelError, probePrinterNotReady, 0).WithDetailIn(st.ProblemIn)
			}

			return device.NewCheck(device.LevelOK, probePrinterReady, 0).WithDetail(st.Queue)
		},

		func(ctx context.Context, s device.Settings) device.Check {
			switch {
			case s.PaperLeft <= 0:
				return device.NewCheck(device.LevelError, probePaperEmpty, probePaperEmptyDetail)
			case s.PaperLeft == 1:
				return device.NewCheck(device.LevelWarning, probePaperLast, probePaperLowDetail)
			case s.PaperLeft < 10:
				return device.NewCheck(device.LevelWarning, probePaperLow, probePaperLowDetail, i18n.Int("n", s.PaperLeft))
			default:
				return device.NewCheck(device.LevelOK, probePaperLeft, probePaperLeftDetail, i18n.Int("n", s.PaperLeft))
			}
		},

		func(ctx context.Context, s device.Settings) device.Check {
			switch poller.State() {
			case relay.StateReady:
				return device.NewCheck(device.LevelOK, probeUploadReady, probeUploadReadyDetail)
			case relay.StateOff:
				return device.NewCheck(device.LevelWarning, probeNoUpload, probeNoUploadDetail)
			default:
				return device.NewCheck(device.LevelWarning, probeUploadUnreachable, probeUploadUnreachableDetail)
			}
		},

		func(ctx context.Context, s device.Settings) device.Check {
			if d.Camera == nil {
				return device.NewCheck(device.LevelOK, probeCameraOff, probeCameraOffDetail)
			}

			st := d.Camera.Status()
			if st.State == camera.StateConnected {
				return device.NewCheck(device.LevelOK, probeCameraReady, 0).WithDetail(st.Model)
			}

			return device.NewCheck(device.LevelWarning, probeNoCamera, probeNoCameraDetail)
		},
	}
}
