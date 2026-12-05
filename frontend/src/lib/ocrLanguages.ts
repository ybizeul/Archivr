// Names for the Tesseract language codes that Archivr's Docker image ships, and for the
// other codes people commonly install. Any installed code that is not listed here is still
// shown, labelled with its code.
export const OCR_LANGUAGE_NAMES: Record<string, string> = {
  afr: 'Afrikaans',
  ara: 'Arabic',
  bul: 'Bulgarian',
  cat: 'Catalan',
  ces: 'Czech',
  chi_sim: 'Chinese (simplified)',
  chi_tra: 'Chinese (traditional)',
  dan: 'Danish',
  deu: 'German',
  ell: 'Greek',
  eng: 'English',
  fin: 'Finnish',
  fra: 'French',
  heb: 'Hebrew',
  hin: 'Hindi',
  hrv: 'Croatian',
  hun: 'Hungarian',
  ind: 'Indonesian',
  ita: 'Italian',
  jpn: 'Japanese',
  kor: 'Korean',
  nld: 'Dutch',
  nor: 'Norwegian',
  pol: 'Polish',
  por: 'Portuguese',
  ron: 'Romanian',
  rus: 'Russian',
  slk: 'Slovak',
  spa: 'Spanish',
  swe: 'Swedish',
  tha: 'Thai',
  tur: 'Turkish',
  ukr: 'Ukrainian',
  vie: 'Vietnamese',
}

// osd is the orientation data, not a language to read.
const NOT_LANGUAGES = new Set(['osd'])

export function splitLanguages(value: string): string[] {
  return value.split('+').filter(Boolean)
}

export function ocrLanguageName(code: string): string {
  return OCR_LANGUAGE_NAMES[code] ?? code
}

// The codes to offer as checkboxes: everything installed plus anything already selected
// (so a language whose data went missing can still be unticked), sorted by name.
export function ocrLanguageChoices(installed: string[], selected: string[]): string[] {
  const codes = new Set([...installed, ...selected].filter((c) => !NOT_LANGUAGES.has(c)))
  return [...codes].sort((a, b) => ocrLanguageName(a).localeCompare(ocrLanguageName(b)))
}
