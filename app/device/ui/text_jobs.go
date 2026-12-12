package uidevice

import "github.com/worldiety/i18n"

// Die Texte der Aufträge: die Liste, die Karte des Druckers und der
// Fortschritt eines Druckvorgangs.

// Der Zustand des Druckers; ihn zeigt auch die Karte auf dem
// Home-Bildschirm.
var (
	txtJobsPrinterReady    = str("jobs.printer.ready", "Bereit", "Ready")
	txtJobsPrinterTestMode = str("jobs.printer.test", "Testbetrieb", "Test Mode")
	txtJobsPrinterFault    = str("jobs.printer.fault", "Gestört", "Error")
)

// Die Liste der Aufträge.
var (
	txtJobsEmpty       = str("jobs.empty", "Noch keine Aufträge", "No Jobs Yet")
	txtJobsEmptyDetail = str("jobs.empty.detail", "Gedruckte Blätter erscheinen hier.", "Printed sheets appear here.")
	txtJobsSection     = str("jobs.section", "DRUCKAUFTRÄGE", "PRINT JOBS")
	txtJobsRetry       = str("jobs.retry", "Wiederholen", "Retry")
	txtJobsSheetOf     = vstr("jobs.sheet", "Blatt {sheet} von {sheets}", "Sheet {sheet} of {sheets}")
	txtJobsNoPrinter   = str("jobs.printer.none",
		"Kein Drucker eingerichtet – Aufträge laufen durch, gedruckt wird nichts.",
		"No printer set up. Jobs go through, but nothing is printed.")
)

// Die Karte des Druckers und ihre Handgriffe.
var (
	txtJobsPaperLoaded = str("jobs.paper.changed", "Papier gewechselt", "Paper Changed")
	txtJobsPaperReset  = str("jobs.paper.reset", "Papiervorrat zurückgesetzt, der Drucker läuft weiter.", "Paper count reset, the printer carries on.")
	// txtJobsPaperRetried meldet die Aufträge, die nach dem Wechsel
	// nachgedruckt werden.
	txtJobsPaperRetried = qstr("jobs.paper.retried",
		i18n.Quantities{One: "Papier gewechselt. 1 Bild wird nachgedruckt.", Other: "Papier gewechselt. {n} Bilder werden nachgedruckt."},
		i18n.Quantities{One: "Paper changed. 1 picture is being reprinted.", Other: "Paper changed. {n} pictures are being reprinted."})
	txtJobsResumePrinter = str("jobs.printer.resume", "Drucker freigeben", "Resume Printer")
	txtJobsPrinterRuns   = str("jobs.printer.resumed", "Der Drucker läuft wieder.", "The printer is running again.")
	// txtJobsPaperLeft ist der Vorrat, „80 von 120 Blatt übrig“; n ist die
	// Kapazität.
	txtJobsPaperLeft = qstr("jobs.paper.left",
		i18n.Quantities{One: "{left} von {n} Blatt übrig", Other: "{left} von {n} Blatt übrig"},
		i18n.Quantities{One: "{left} of {n} sheet left", Other: "{left} of {n} sheets left"})
)

// Der Fortschritt eines Druckvorgangs.
var (
	txtJobsBatchPrinting = str("jobs.batch.printing", "Wird gedruckt", "Printing")
	txtJobsBatchDone     = str("jobs.batch.done", "Fertig gedruckt", "Printing Complete")
	// txtJobsBatchSheets sind die gedruckten Blätter.
	txtJobsBatchSheets = qstr("jobs.batch.sheets",
		i18n.Quantities{One: "1 Blatt", Other: "{n} Blätter"},
		i18n.Quantities{One: "1 sheet", Other: "{n} sheets"})
	txtJobsBatchIncomplete = str("jobs.batch.incomplete", "Nicht alles gedruckt", "Not Everything Printed")
	// txtJobsBatchMissing sind die Blätter, die fehlen; n ist die Zahl aller.
	txtJobsBatchMissing = qstr("jobs.batch.missing",
		i18n.Quantities{One: "{failed} von {n} Blatt fehlen", Other: "{failed} von {n} Blatt fehlen"},
		i18n.Quantities{One: "{failed} of {n} sheet didn't print", Other: "{failed} of {n} sheets didn't print"})
	txtJobsBatchContinue = str("jobs.batch.continue", "Eingelegt – weiter drucken", "Loaded – Continue Printing")
	txtJobsBatchHint     = str("jobs.batch.hint",
		"Der CZ-01 zieht jedes Blatt viermal durch: Gelb, Magenta, Cyan und die Schutzschicht. Bitte nicht daran ziehen.",
		"The CZ-01 feeds each sheet through four times: yellow, magenta, cyan and the protective coat. Please don't pull on it.")
	// txtJobsBatchProblem sagt, was bei problem zu tun ist.
	txtJobsBatchProblem = vstr("jobs.batch.problem",
		"{problem} – neues Papier und Farbband einlegen, dann weiter drucken. Kein Blatt wird doppelt gedruckt.",
		"{problem} – load new paper and ribbon, then continue printing. No sheet is printed twice.")
)
