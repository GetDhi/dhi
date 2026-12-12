# Supported languages

`catalog.json` is shared by backend validation and the admin language picker.
It is generated from Unicode CLDR 48.0.0: English language names, available and
default-content locales, documented language/script combinations, likely
subtags, and script direction metadata. Unsupported identifiers and entries
without known script metadata are excluded. It is a supported catalogue, not
an exhaustive list of every possible BCP 47 tag. Display names remain editable;
codes and direction come from this catalogue.

Regenerate from the pinned official CLDR release:

```sh
python3 scripts/update_languages.py
```

To use previously downloaded source files, pass `--source-dir /path/to/files`.
The generator also copies the Unicode license into `LICENSE-UNICODE.txt`.

Verify catalogue and search behavior:

```sh
go test ./internal/locales ./internal/schema
cd admin
node --experimental-strip-types --test scripts/languages.test.mjs
```
