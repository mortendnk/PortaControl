package i18n

// de is the German catalog. Keys are the English format strings used in the
// code; keep the fmt verbs (%s, %d, %.1f, %q, %%) and their order, or reorder
// them with explicit indexes (%[2]s).
var de = map[string]string{
	// notifications
	"%s: unreachable":             "%s: nicht erreichbar",
	"%s: reachable again":         "%s: wieder erreichbar",
	"%s: clean the filter":        "%s: Filter reinigen",
	"%s: error code %d":           "%s: Fehlercode %d",
	"%s: self cleaning finished":  "%s: Selbstreinigung beendet",
	"%s: %.1f °C – above %.1f °C": "%s: %.1f °C – über %.1f °C",
	"%s: %.1f °C – below %.1f °C": "%s: %.1f °C – unter %.1f °C",
	"%s: %s failed":               "%s: %s fehlgeschlagen",
	"%s: %s ran (%s)":             "%s: %s ausgeführt (%s)",

	"The device reports that the filter should be cleaned.": "Die Anlage meldet, dass der Filter gereinigt werden sollte.",

	"The device reports error code %d. See the error table in the user manual for its meaning.": "Die Anlage meldet Fehlercode %d. Bedeutung siehe Fehlertabelle in der Bedienungsanleitung.",

	"PortaControl: test message": "PortaControl: Testnachricht",
	"Notifications work.":        "Benachrichtigungen funktionieren.",

	// automation
	"Timer":                                "Timer",
	"On timer":                             "Einschalt-Timer",
	"Off timer":                            "Ausschalt-Timer",
	"Weekly program %s":                    "Wochenprogramm %s",
	"Weekly program %s (manual)":           "Wochenprogramm %s (manuell)",
	"Weekly program %s failed":             "Wochenprogramm %s fehlgeschlagen",
	"Weekly program %s ran":                "Wochenprogramm %s ausgeführt",
	"Weekly program %q skipped once today": "Wochenprogramm %q heute einmal übersprungen",
	"Rule %s (%.1f)":                       "Regel %s (%.1f)",
	"Rule %s failed":                       "Regel %s fehlgeschlagen",
	"Rule %s fired":                        "Regel %s ausgelöst",
	"Scene":                                "Szene",
	"Program":                              "Programm",
	"Rule":                                 "Regel",

	// log
	"%s: switched on":       "%s: eingeschaltet",
	"%s: switched off":      "%s: ausgeschaltet",
	"%s: new address %s":    "%s: neue Adresse %s",
	"Device %s set up (%s)": "Anlage %s eingerichtet (%s)",
	"Device removed":        "Anlage entfernt",

	"Midea account %s logged in, %d device(s) in the account": "Midea-Konto %s angemeldet, %d Anlage(n) im Konto",

	// description of a command
	"on":                      "ein",
	"off":                     "aus",
	"%s on":                   "%s an",
	"%s off":                  "%s aus",
	"mode %s":                 "Modus %s",
	"fan auto":                "Lüfter Auto",
	"fan %d %%":               "Lüfter %d %%",
	"power limit %d %%":       "Leistung %d %%",
	"device on-timer %d min":  "Gerätetimer ein %d min",
	"device off-timer %d min": "Gerätetimer aus %d min",
	"no change":               "keine Änderung",

	// modes and functions (also Home Assistant entity names)
	"Auto":                "Auto",
	"Cool":                "Kühlen",
	"Dry":                 "Entfeuchten",
	"Heat":                "Heizen",
	"Fan only":            "Lüften",
	"Swing":               "Schwenken",
	"Eco":                 "Eco",
	"Turbo":               "Turbo",
	"Sleep":               "Schlafmodus",
	"Ionizer":             "Ionisierer",
	"Frost protection":    "Frostschutz",
	"Quiet outdoor":       "Außengerät leise",
	"iECO":                "iECO",
	"Self clean":          "Selbstreinigung",
	"Beep":                "Signalton",
	"Display":             "Anzeige",
	"Indoor temperature":  "Innentemperatur",
	"Outdoor temperature": "Außentemperatur",
	"Power":               "Leistung",
	"Energy total":        "Verbrauch gesamt",
	"Energy today":        "Verbrauch heute",
	"Error code":          "Fehlercode",
	"Clean the filter":    "Filter reinigen",
	"Power limit":         "Leistungsbegrenzung",
	"Start self cleaning": "Selbstreinigung starten",
}
