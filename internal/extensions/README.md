# Declarative extensions

Extensions are deployment-managed JSON manifests. The admin **Available** tab lists bundled packages and manifests deployed in `extensions.local_dir` (`data/extensions` by default, or `DHI_EXTENSIONS_LOCAL_DIR`). It does not download or execute plugins.

A deployment loads manifests at startup from `*.json` files or `<package>/extension.json` directories. Restart the CMS after changing them. Package keys must be unique, including bundled keys. Contribution keys must be unique within each kind and cannot replace built-in fields, document nodes, or automation actions. Invalid definitions stop startup with an error.

## Supported contributions

- Fields use `text`, `textarea`, `number`, `boolean`, or `url` storage. Existing inputs include text, textarea, color, code, number, rating, boolean, and URL. The manifest validator checks input/storage compatibility.
- Blocks have manifest-defined fields. Callout and button styles with their known fields have native editor support. Extra fields and unknown styles retain their existing read-only fallback and support labels; installing a package does not make those blocks fully editable.
- Automation actions use the existing `http_request` or `log` handler. HTTP actions support handler defaults for method and headers, editable configuration, and interpolation. They do not load custom code.

Settings support text, textarea, number, boolean, select, and URL values. Managers can supply required package settings before installation. Server validation applies both when installing and saving. Omitted settings on a status change preserve existing values. Secret values and their manifest defaults are redacted for users without site-management permission. Exports and duplication omit extension secrets without that permission; required secrets must be supplied again before import. Secret settings are stored with the installation; they are not a separate encrypted credential store.

## Installation lifecycle

Installations, enabled state, and settings belong to a space. Site-management permission is required to change them; read-only API keys cannot mutate them. Management operations write audit events.

Disabling or uninstalling a package is blocked while its contributions are used in collection schemas, working document content, published document snapshots, or automation flows. Historical versions remain historical data; restoring them still requires valid, available contributions. Uninstall deletes the installation and its settings, not deployed manifest files. Missing deployment manifests remain visible as unavailable installations; restore the manifest to manage them safely.

`installed_version` records the version at installation. Saving settings or toggling status does not upgrade that marker. Runtime definitions come from the deployed manifest. There is no automatic migration, compatibility resolver, or rollback: deploy compatible changes and migrate content explicitly before replacing definitions.

Lifecycle event subscription is an internal Go API, not an executable hook declared by a manifest. Arbitrary frontend/backend code, binaries, dependency management, and remote plugin distribution are deferred.

## Verification

Run `go test ./internal/extensions ./internal/extensionspec ./internal/extensionsupport ./internal/automation ./internal/handler/api`. Set `DHI_TEST_DATABASE_URL` to a local PostgreSQL database to exercise installation, settings, space isolation, and removal safeguards in a temporary schema that is removed after the test.
