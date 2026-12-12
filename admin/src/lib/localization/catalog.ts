// Shared with backend validation; generated from Unicode CLDR by scripts/update_languages.py.
import data from "../../../../internal/locales/catalog.json" with { type: "json" };

export type LanguageOption = {
  code: string;
  label: string;
  direction: "ltr" | "rtl";
};
export const languages = data.languages as LanguageOption[];
const byCode = new Map(languages.map((language) => [language.code, language]));
export function findLanguage(code: string): LanguageOption | undefined {
  return byCode.get(code.trim().toLowerCase().replaceAll("_", "-"));
}
function normalize(value: string): string {
  return value.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().replaceAll("_", "-");
}
const searchTerms = new Map(
  languages.map((language) => [language.code, normalize(`${language.label} ${language.code}`)]),
);
export function searchLanguages(options: LanguageOption[], query: string): LanguageOption[] {
  const tokens = normalize(query.trim()).split(/\s+/).filter(Boolean);
  return options.filter((option) =>
    tokens.every((token) => searchTerms.get(option.code)?.includes(token)),
  );
}
