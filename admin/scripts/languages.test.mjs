import { test } from "node:test";
import assert from "node:assert/strict";
import { languages, findLanguage, searchLanguages } from "../src/lib/localization/catalog.ts";

test("catalogue includes regional and script variants with their own direction", () => {
  assert.equal(findLanguage(" PT_BR ").label, "Brazilian Portuguese");
  assert.equal(findLanguage("en-US").direction, "ltr");
  assert.equal(findLanguage("az-Arab").direction, "rtl");
  assert.equal(findLanguage("az-Latn").direction, "ltr");
  assert.equal(findLanguage("ff-Adlm").direction, "rtl");
  assert.equal(findLanguage("zh-Hant-TW").direction, "ltr");
  assert.equal(findLanguage("x-custom"), undefined);
  assert.equal(new Set(languages.map(language => language.code)).size, languages.length);
});

test("search accepts names, case-insensitive codes, underscores, and unaccented names", () => {
  assert.ok(searchLanguages(languages, "portuguese brazil").some(language => language.code === "pt-br"));
  assert.ok(searchLanguages(languages, "PT_BR").some(language => language.code === "pt-br"));
  assert.ok(searchLanguages(languages, "bokmal").some(language => language.code === "nb"));
  assert.deepEqual(searchLanguages(languages, "zz-unknown"), []);
});
