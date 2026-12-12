#!/usr/bin/env python3
"""Generate the shared supported-language catalogue from Unicode CLDR.

Run: python3 scripts/update_languages.py [--source-dir /path/to/downloaded/files]
Uses CLDR's English language names, available locales, documented script variants,
likely subtags, and script direction metadata. Requires no browser/ICU data.
"""
import argparse
import json
from pathlib import Path
import re
import urllib.request

VERSION = "48.0.0"
BASE = f"https://raw.githubusercontent.com/unicode-org/cldr-json/{VERSION}/"
FILES = {
    "availableLocales.json": "cldr-json/cldr-core/availableLocales.json",
    "defaultContent.json": "cldr-json/cldr-core/defaultContent.json",
    "scriptMetadata.json": "cldr-json/cldr-core/scriptMetadata.json",
    "languageData.json": "cldr-json/cldr-core/supplemental/languageData.json",
    "likelySubtags.json": "cldr-json/cldr-core/supplemental/likelySubtags.json",
    **{f"{name}.json": f"cldr-json/cldr-localenames-full/main/en/{name}.json"
       for name in ("languages", "scripts", "territories", "variants")},
    "LICENSE": "LICENSE",
}
ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-dir", type=Path)
    args = parser.parse_args()
    raw = {name: (args.source_dir / name).read_bytes() if args.source_dir
           else urllib.request.urlopen(BASE + path, timeout=30).read()
           for name, path in FILES.items()}
    data = {name: json.loads(content) for name, content in raw.items() if name.endswith(".json")}
    names = {name: data[f"{name}.json"]["main"]["en"]["localeDisplayNames"][name]
             for name in ("languages", "scripts", "territories", "variants")}
    language_data = data["languageData.json"]["supplemental"]["languageData"]
    likely = data["likelySubtags.json"]["supplemental"]["likelySubtags"]
    scripts = data["scriptMetadata.json"]["scriptMetadata"]
    candidates = set(data["availableLocales.json"]["availableLocales"]["full"])
    candidates.update(data["defaultContent.json"]["defaultContent"])
    candidates.update(key for key in names["languages"]
                      if "-alt-" not in key and "-menu-" not in key)
    for key, value in language_data.items():
        base = key.removesuffix("-alt-secondary")
        if base in names["languages"]:
            candidates.add(base)
            candidates.update(f"{base}-{script}" for script in value.get("_scripts", []))

    entries = {}
    for tag in sorted(candidates):
        if not re.fullmatch(r"[a-z]{2,8}(?:-[A-Za-z0-9]{1,8})*", tag):
            continue
        parts = tag.split("-")
        base = parts[0]
        if base in {"und", "mul", "zxx"} or base not in names["languages"]:
            continue
        explicit_script = next((p for p in parts[1:] if len(p) == 4 and p.istitle()), None)
        region = next((p for p in parts[1:] if (len(p) == 2 and p.isupper()) or p.isdigit()), None)
        script = explicit_script
        if not script:
            for key in (tag, f"{base}-{region}" if region else base, base):
                if key in likely:
                    script = likely[key].split("-")[1]
                    break
        if not script:
            script = next(iter(language_data.get(base, {}).get("_scripts", [])), None)
        if script not in scripts:
            continue  # Do not offer an entry whose direction cannot be determined.
        qualifiers = []
        if explicit_script:
            qualifiers.append(names["scripts"].get(explicit_script, explicit_script))
        if region:
            qualifiers.append(names["territories"].get(region, region))
        for part in parts[1:]:
            if part not in (explicit_script, region):
                qualifiers.append(names["variants"].get(part.upper(), part))
        label = names["languages"].get(tag)
        if not label:
            label = names["languages"][base] + (f" ({', '.join(qualifiers)})" if qualifiers else "")
        entries[tag.lower()] = {
            "code": tag.lower(), "label": label,
            "direction": "rtl" if scripts[script].get("rtl") == "YES" else "ltr",
        }
    catalog = {
        "source": f"Unicode CLDR {VERSION}", "source_url": BASE,
        "languages": sorted(entries.values(), key=lambda item: (item["label"].casefold(), item["code"])),
    }
    destination = ROOT / "internal/locales"
    destination.mkdir(exist_ok=True)
    (destination / "catalog.json").write_text(json.dumps(catalog, ensure_ascii=False, indent=2) + "\n")
    (destination / "LICENSE-UNICODE.txt").write_bytes(raw["LICENSE"])
    print(f"Generated {len(entries)} supported languages and locale variants from CLDR {VERSION}.")


if __name__ == "__main__":
    main()
