// Pinned CLDR data. Run from any directory: node admin/scripts/update-timezones.mjs
// An optional directory argument supplies previously downloaded source files.
import { readFile, writeFile } from "node:fs/promises";
const version = "48.0.0";
const base = `https://raw.githubusercontent.com/unicode-org/cldr-json/${version}/cldr-json`;
async function source(file, url) {
  if (process.argv[2]) return readFile(`${process.argv[2]}/${file}`, "utf8");
  const response = await fetch(url);
  if (!response.ok) throw Error(`${url}: ${response.status}`);
  return response.text();
}
const zones = JSON.parse(
  await source("dhi-cldr-timezone.json", `${base}/cldr-bcp47/bcp47/timezone.json`),
).keyword.u.tz;
const countries = JSON.parse(
  await source(
    "dhi-cldr-territories.json",
    `${base}/cldr-localenames-full/main/en/territories.json`,
  ),
).main.en.localeDisplayNames.territories;
const rows = [];
for (const [key, zone] of Object.entries(zones)) {
  if (key.startsWith("_") || !zone._alias || key === "unk") continue;
  const aliases = zone._alias.split(" ");
  // UTS #35 Time Zone Identifiers: explicit region overrides the region encoded
  // in five-character short IDs. Other lengths have no associated region.
  const region = zone._region ?? (key.length === 5 ? key.slice(0, 2).toUpperCase() : undefined);
  if (region && !countries[region]) throw Error(`Unknown CLDR region: ${region}`);
  rows.push({
    id: key === "utc" ? "UTC" : (zone._iana ?? aliases[0]),
    country: region ? countries[region] : "",
    aliases,
  });
}
rows.sort((a, b) => a.id.localeCompare(b.id, "en"));
await writeFile(
  new URL("../src/lib/regional/timezones.json", import.meta.url),
  JSON.stringify(rows, null, 2) + "\n",
);
const license = await source(
  "dhi-cldr-LICENSE",
  "https://raw.githubusercontent.com/unicode-org/cldr/release-48/LICENSE",
);
await writeFile(new URL("../src/lib/regional/CLDR-LICENSE", import.meta.url), license);
console.log(`Generated ${rows.length} timezone records from CLDR ${version}`);
