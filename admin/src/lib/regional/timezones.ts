import data from "./timezones.json" with { type: "json" };

export type TimezoneOption = {
  value: string;
  label: string;
  search: string;
};
const aliases = new Map(
  data.flatMap((zone) =>
    [zone.id, ...zone.aliases].map((alias) => [alias.toLowerCase(), zone.id] as const),
  ),
);

export function preferredTimezone(value: string): string {
  return aliases.get(value.trim().toLowerCase()) ?? value.trim();
}

function normalize(value: string): string {
  return value
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .replaceAll("_", " ")
    .replaceAll("−", "-");
}

export function timezoneOffset(timeZone: string, now = new Date()): string {
  const name = new Intl.DateTimeFormat("en", {
    timeZone,
    timeZoneName: "longOffset",
  })
    .formatToParts(now)
    .find((part) => part.type === "timeZoneName")!.value;
  return name === "GMT" ? "UTC+00:00" : name.replace("GMT", "UTC");
}

export function timezoneOptions(now = new Date()): TimezoneOption[] {
  return data
    .flatMap((zone) => {
      try {
        // Some browsers know an older name only. Keep the preferred IANA value.
        const supported = [zone.id, ...zone.aliases].find((id) => {
          try {
            new Intl.DateTimeFormat("en", { timeZone: id });
            return true;
          } catch {
            return false;
          }
        });
        if (!supported) return [];
        const offset = timezoneOffset(supported, now);
        const city = zone.id.split("/").at(-1)!.replaceAll("_", " ");
        const name = zone.country ? `${zone.country} — ${city}` : zone.id;
        const numericOffset = offset.slice(3);
        const shortOffset = numericOffset.replace(/^([+-])0/, "$1");
        const label = `${name} · ${offset}`;
        return [
          {
            value: zone.id,
            label,
            search: normalize(
              [
                label,
                zone.id,
                ...zone.aliases,
                offset.replace("UTC", "GMT"),
                numericOffset.replace(":", ""),
                shortOffset,
                shortOffset.replace(":", ""),
                `UTC${shortOffset}`,
                `GMT${shortOffset}`,
              ].join(" "),
            ),
          },
        ];
      } catch {
        return [];
      }
    })
    .sort((a, b) => a.label.localeCompare(b.label, "en"));
}

export function searchTimezones(options: TimezoneOption[], query: string): TimezoneOption[] {
  const tokens = normalize(query.trim()).split(/\s+/).filter(Boolean);
  return options.filter((option) => tokens.every((token) => option.search.includes(token)));
}
