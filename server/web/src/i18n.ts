// English is the source language: every UI text is written in English and
// wrapped in t(). Translations live in ./locales/<lang>.ts and map the English
// text to the translated one; a missing entry falls back to English.
//
// Adding a language: copy locales/de.ts to locales/<lang>.ts, translate the
// values, and register it in CATALOGS and LANGUAGES below.

import de from "./locales/de";

const CATALOGS: Record<string, Record<string, string>> = { de };

/** Languages offered in the settings (code → native name). */
export const LANGUAGES: { code: string; name: string }[] = [
  { code: "en", name: "English" },
  { code: "de", name: "Deutsch" },
];

let lang = "en";

/** Sets the UI language: "auto" (or empty) follows the browser. */
export function setLanguage(l: string) {
  if (l === "auto" || !l) {
    const pref = (navigator.languages?.length ? navigator.languages : [navigator.language ?? "en"]).map((x) => x.toLowerCase().split("-")[0]);
    lang = pref.find((x) => x === "en" || x in CATALOGS) ?? "en";
  } else {
    lang = l === "en" || l in CATALOGS ? l : "en";
  }
  document.documentElement.lang = lang;
}

export function language() {
  return lang;
}

/**
 * Translates an English UI text. Placeholders like {name} are replaced from
 * vars after translation, so translations can move them around.
 */
export function t(s: string, vars?: Record<string, string | number>): string {
  let out = lang === "en" ? s : (CATALOGS[lang]?.[s] ?? s);
  if (vars) for (const [k, v] of Object.entries(vars)) out = out.split(`{${k}}`).join(String(v));
  return out;
}

const locale = () => (lang === "en" ? navigator.language || "en-GB" : lang);

export function fmtNum(v: number | null | undefined, digits = 1): string {
  if (v === null || v === undefined || Number.isNaN(v)) return "–";
  return v.toLocaleString(locale(), { minimumFractionDigits: digits, maximumFractionDigits: digits });
}

export function fmtTemp(v: number | null | undefined, digits = 1): string {
  if (v === null || v === undefined) return "–";
  return fmtNum(v, digits) + " °C";
}

export function fmtMoney(v: number | null | undefined, currency = "EUR"): string {
  if (v === null || v === undefined) return "–";
  try {
    return v.toLocaleString(locale(), { style: "currency", currency });
  } catch {
    return fmtNum(v, 2) + " " + currency;
  }
}

export function fmtTime(iso: string | number | Date | null | undefined): string {
  if (!iso) return "–";
  const d = new Date(iso);
  return d.toLocaleTimeString(locale(), { hour: "2-digit", minute: "2-digit" });
}

export function fmtDateTime(iso: string | number | Date | null | undefined): string {
  if (!iso) return "–";
  const d = new Date(iso);
  const today = new Date();
  const sameDay = d.toDateString() === today.toDateString();
  const tomorrow = new Date(today.getTime() + 86400000).toDateString() === d.toDateString();
  const time = fmtTime(d);
  if (sameDay) return t("today {time}", { time });
  if (tomorrow) return t("tomorrow {time}", { time });
  return d.toLocaleDateString(locale(), { weekday: "short", day: "2-digit", month: "2-digit" }) + " " + time;
}

export function fmtAgo(iso: string | null | undefined): string {
  if (!iso) return "–";
  const s = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 1000));
  if (s < 60) return t("{n} s ago", { n: s });
  const m = Math.round(s / 60);
  if (m < 60) return t("{n} min ago", { n: m });
  return fmtDateTime(iso);
}

export const MODES: { id: "cool" | "heat" | "dry" | "fan" | "auto"; label: string; color: string }[] = [
  { id: "cool", label: "Cool", color: "var(--cool)" },
  { id: "heat", label: "Heat", color: "var(--heat)" },
  { id: "dry", label: "Dry", color: "var(--dry)" },
  { id: "fan", label: "Fan only", color: "var(--fan)" },
  { id: "auto", label: "Auto", color: "var(--auto)" },
];

export function modeColor(m?: string) {
  return MODES.find((x) => x.id === m)?.color ?? "var(--muted)";
}

export function modeLabel(m?: string) {
  return t(MODES.find((x) => x.id === m)?.label ?? "Auto");
}

export const FAN_PRESETS = [
  { v: 20, label: "Silent" },
  { v: 40, label: "Low" },
  { v: 60, label: "Medium" },
  { v: 80, label: "High" },
  { v: 100, label: "Max" },
];

export function fanLabel(v: number) {
  if (v === 102) return t("Auto");
  const p = FAN_PRESETS.find((x) => x.v === v);
  return p ? t(p.label) : `${v} %`;
}

/** Weekdays in display order (Monday first), d = JavaScript day number. */
export const WEEKDAYS = [1, 2, 3, 4, 5, 6, 0].map((d) => ({
  d,
  // 2024-01-01 was a Monday.
  get l() {
    return new Date(2024, 0, d === 0 ? 7 : d).toLocaleDateString(locale(), { weekday: "short" }).replace(".", "").slice(0, 2);
  },
}));
