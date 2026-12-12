package printing

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/torbenschinke/eventprint/pkg/localerr"
)

// Die Fehler des Druckens, die eine Person auf dem Bildschirm liest, gibt es
// auf Deutsch und Englisch. Error() bleibt der deutsche Satz für Protokoll
// und Tests; die Oberfläche zeigt sie mit localerr.Text in der Sprache des
// Geräts. Was nur ein Werkzeug oder das Protokoll betrifft, etwa PPD, Raster
// und CUPS, bleibt englisch und unübersetzt.
var (
	msgNoPhoto = localerr.Msg("printing.no-photo",
		"es ist kein Foto ausgewählt",
		"no photo is selected")

	msgPhotoGone = localerr.Msg("printing.photo-gone",
		"Das Foto wurde gelöscht, bevor es gedruckt werden konnte.",
		"The photo was deleted before it could be printed.")

	msgJobsPending = localerr.Msg("printing.jobs-pending",
		"Erst wenn alle Aufträge gedruckt oder abgebrochen sind, lassen sich die Bilder löschen.",
		"The pictures can only be deleted once all jobs are printed or canceled.")

	msgJobUnknown = localerr.Msg("printing.job-unknown",
		"Der Druckauftrag existiert nicht mehr.",
		"The print job no longer exists.")

	msgJobRunning = localerr.Msg("printing.job-running",
		"Dieser Druckauftrag wird gerade abgearbeitet.",
		"This print job is being processed right now.")

	msgShuttingDown = localerr.Msg("printing.shutting-down",
		"Der Druckauftrag wurde nicht mehr angenommen.",
		"The print job was no longer accepted.")

	msgQueueFull = localerr.Msg("printing.queue-full",
		"Der Drucker kommt nicht hinterher. Bitte prüfe den Druckstatus, bevor weitere Aufträge gestartet werden.",
		"The printer cannot keep up. Please check the print status before starting more jobs.")

	// msgResumeRefused nennt den Befehl, mit dem sich der Drucker von Hand
	// freigeben lässt; {printer} ist die Warteschlange.
	msgResumeRefused = localerr.Msg("printing.resume-refused",
		"CUPS hat die Freigabe abgelehnt. Im Terminal hilft 'sudo cupsenable {printer}'.",
		"CUPS refused to resume the printer. In a terminal, 'sudo cupsenable {printer}' helps.")
)

// Der Zustand des Druckers in einem Satz, wie ihn [PrinterStatus.Problem]
// auf Deutsch und [PrinterStatus.ProblemIn] in der Sprache der Oberfläche
// liefert. Was CUPS und Gutenprint melden, steht als Wert darin, wie es ist.
// "Weiter drucken" ist der Knopf im Fortschritt eines Druckvorgangs; das
// Englische nennt ihn so, wie die Oberfläche ihn beschriftet.
var (
	// statusUnknown endet mit dem Fehler der Abfrage, {err}.
	statusUnknown = text("status.unknown",
		"Der Zustand des Druckers konnte nicht ermittelt werden: {err}",
		"The printer’s status could not be determined: {err}")

	statusNoQueue = text("status.no-queue",
		"Die Warteschlange {queue} ist in CUPS nicht eingerichtet.",
		"The queue {queue} is not set up in CUPS.")

	// statusPaused nennt vorn die Ursache, {cause}: einen Satz samt
	// Leerzeichen dahinter oder nichts.
	statusPaused = text("status.paused",
		"Der Drucker ist angehalten. {cause}Die Fotobox gibt ihn in kurzen Abständen selbst wieder frei; nach einem Wechsel geht es mit \"Weiter drucken\" sofort weiter.",
		"The printer is paused. {cause}The box tries to resume it every few moments; after changing paper or ribbon, “Loaded – Continue Printing” continues right away.")

	statusDetached = text("status.detached",
		"Der Drucker ist nicht angeschlossen oder ausgeschaltet. Einschalten und USB-Kabel prüfen; danach geht es von selbst weiter.",
		"The printer is not connected or switched off. Switch it on and check the USB cable; printing then continues by itself.")

	statusRejecting = text("status.rejecting",
		"Die Warteschlange nimmt keine neuen Aufträge an.",
		"The queue is not accepting new jobs.")

	causeMedia = text("status.cause.media",
		"Papier oder Farbband ist leer.",
		"The paper or ribbon has run out.")

	causeUSB = text("status.cause.usb",
		"Die USB-Verbindung zum Drucker ist abgerissen.",
		"The USB connection to the printer was lost.")
)

// Die Sätze, die die Fotobox selbst in [Job.Message] schreibt. Die Meldung
// bleibt mit dem Auftrag auf Deutsch gespeichert; [Job.MessageIn] erkennt
// diese Sätze wieder und gibt sie in der Sprache der Oberfläche. Was CUPS
// meldet, ist englisch und bleibt, wie es ist.
var (
	jobCanceled = text("job.canceled",
		"Abgebrochen.",
		"Canceled.")

	// jobNotExecuted nennt den unübersetzten IPP-Grund, {reason}.
	jobNotExecuted = text("job.not-executed",
		"Der Drucker hat den Auftrag nicht ausgeführt ({reason}).",
		"The printer did not carry out the job ({reason}).")

	jobInterrupted = text("job.interrupted",
		"Der Auftrag wurde durch einen Neustart der Fotobox unterbrochen.",
		"The job was interrupted when the box restarted.")

	jobTooOld = text("job.too-old",
		"Der Auftrag lag beim Neustart zu lange zurück und wurde nicht mehr automatisch gedruckt. Über 'Wiederholen' lässt er sich bewusst erneut ausgeben.",
		"When the box restarted, the job was too old to be printed automatically. To print it anyway, tap “Retry”.")

	jobNoID = text("job.no-id",
		"lp hat keine Auftragskennung gemeldet, der Verbleib des Auftrags ist unbekannt.",
		"lp did not report a job ID, so what became of the job is unknown.")

	jobVanished = text("job.vanished",
		"CUPS kennt den Auftrag nicht mehr. Er wurde vermutlich außerhalb der Fotobox abgebrochen.",
		"CUPS no longer knows the job. It was probably canceled outside the box.")

	jobShutDown = text("job.shut-down",
		"Die Fotobox wurde beendet. Der Auftrag wurde aus der CUPS-Warteschlange entfernt.",
		"The box was shut down. The job was removed from the CUPS queue.")

	// jobTimeout nennt die Frist, wie time.Duration sie schreibt, {timeout}.
	jobTimeout = text("job.timeout",
		"CUPS hat den Auftrag auch nach {timeout} nicht als abgeschlossen gemeldet. Er wurde aus der Warteschlange entfernt, damit der Drucker ihn nicht später von sich aus nachdruckt. Möglicherweise ist das Blatt dennoch entstanden.",
		"CUPS still had not reported the job as finished after {timeout}. It was removed from the queue so that the printer won’t print it later by itself. The sheet may have been printed anyway.")

	// jobNotRemoved steht hinter einer anderen Meldung, wenn ein
	// aufgegebener Auftrag in CUPS liegen geblieben ist.
	jobNotRemoved = text("job.not-removed",
		"Achtung: Der Auftrag ließ sich nicht aus der CUPS-Warteschlange entfernen. Solange er dort liegt, kann der Drucker ihn erneut ausgeben – im Terminal hilft 'cancel -a'.",
		"Warning: The job could not be removed from the CUPS queue. As long as it is there, the printer may print it again. In a terminal, 'cancel -a' helps.")
)

// text meldet einen Satz des Druckens auf Deutsch und Englisch an, mit
// Platzhaltern wie {queue}.
func text(key, de, en string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("eventprint.printing."+key), i18n.Values{language.German: de, language.English: en})
}

// german ist die Sprache, in der die Fotobox ihre Meldungen festhält.
func german() *i18n.Bundle {
	return i18n.Default.MustMatchBundle(language.German)
}
