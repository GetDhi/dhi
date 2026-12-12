Timezone picker data is generated from Unicode CLDR 48.0.0, using the BCP 47
`timezone.json` identifiers, aliases, preferred IANA names, and region mappings,
and the English `territories.json` country names. Region mappings follow
[UTS #35 Time Zone Identifiers](https://www.unicode.org/reports/tr35/#Time_Zone_Identifiers):
use the explicit region override, otherwise the first two characters of a
five-character short identifier. Non-location zones have no country.

Regenerate with `node admin/scripts/update-timezones.mjs`. Sources are pinned in
that script; the Unicode license is in `CLDR-LICENSE`. No city directory is used:
city labels come from the preferred IANA identifier. Offsets are computed with
Intl for the current instant when the picker opens, including daylight saving.
The UTC entry uses the familiar IANA alias `UTC` rather than `Etc/UTC`.

Run the focused search, alias, region, and seasonal-offset checks with
`npm --prefix admin run test:timezones` (Node 22.6+).
