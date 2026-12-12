import { test } from "node:test";
import assert from "node:assert/strict";
import {
  preferredTimezone,
  searchTimezones,
  timezoneOffset,
  timezoneOptions,
} from "../src/lib/regional/timezones.ts";

const winter = new Date("2026-01-15T12:00:00Z");
const summer = new Date("2026-07-15T12:00:00Z");
const options = timezoneOptions(winter);
const values = (query) => searchTimezones(options, query).map((option) => option.value);

test("preferred names collapse legacy aliases without Intl canonical-name regression", () => {
  for (const [alias, preferred] of [
    ["Asia/Calcutta", "Asia/Kolkata"],
    [" asia/calcutta ", "Asia/Kolkata"],
    ["Asia/Katmandu", "Asia/Kathmandu"],
    ["Europe/Kiev", "Europe/Kyiv"],
    ["US/Eastern", "America/New_York"],
    ["Etc/UTC", "UTC"],
  ])
    assert.equal(preferredTimezone(alias), preferred);
  assert.equal(preferredTimezone("Future/Zone"), "Future/Zone");
  assert.equal(new Set(options.map((option) => option.value)).size, options.length);
  assert.ok(!options.some((option) => option.value === "Asia/Calcutta"));
});

test("country, city, identifier, alias and offset searches find preferred options", () => {
  assert.equal(
    options.find((option) => option.value === "Asia/Kolkata").label,
    "India — Kolkata · UTC+05:30",
  );
  for (const query of [
    "India",
    "Kolkata",
    "Asia/Kolkata",
    "Calcutta",
    "Asia/Calcutta",
    "UTC+05:30",
    "+0530",
    "UTC+5:30",
    "GMT+5:30",
    "India +05:30",
  ]) {
    assert.ok(values(query).includes("Asia/Kolkata"), query);
  }
  assert.ok(values("United States").includes("America/New_York"));
  assert.ok(values("New York").includes("America/New_York"));
  assert.ok(values("Cote").includes("Africa/Abidjan"));
  assert.deepEqual(values("no such timezone"), []);
  assert.equal(values("").length, options.length);
});

test("CLDR region overrides and non-location zones get correct labels", () => {
  assert.ok(
    options.find((option) => option.value === "America/Curacao").label.startsWith("Curaçao —"),
  );
  assert.equal(options.find((option) => option.value === "UTC").label, "UTC · UTC+00:00");
  assert.equal(
    options.find((option) => option.value === "Etc/GMT+5").label,
    "Etc/GMT+5 · UTC-05:00",
  );
});

test("Intl computes seasonal, negative, and fractional offsets for the explicit instant", () => {
  assert.equal(timezoneOffset("America/New_York", winter), "UTC-05:00");
  assert.equal(timezoneOffset("America/New_York", summer), "UTC-04:00");
  assert.equal(timezoneOffset("Asia/Kathmandu", winter), "UTC+05:45");
  assert.equal(timezoneOffset("Pacific/Chatham", winter), "UTC+13:45");
  assert.ok(
    searchTimezones(timezoneOptions(summer), "United States UTC-04:00").some(
      (option) => option.value === "America/New_York",
    ),
  );
});
