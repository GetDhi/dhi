# Editor browser checks

From the project root:

```sh
npm --prefix admin run test:editor
```

Requires Node 22+, Go, and Docker. The runner builds the admin and app, creates
its own PostgreSQL container on a random localhost port, seeds that database,
and runs Playwright against a temporary app instance. It does not use the local
development database or uploads. Its app and database are removed after the run;
failed runs retain screenshots, traces, and the server log in the reported
system temporary directory.

The runner uses installed Google Chrome on Linux when available. Otherwise,
install Playwright's Chromium from `admin/` with `npx playwright install chromium`,
or set `DHI_EDITOR_CHROMIUM_PATH` to a Chromium executable. Install Firefox
with `npx playwright install firefox` from `admin/` for the Firefox projects.

To run one viewport or interaction:

```sh
npm --prefix admin run test:editor -- --project=phone-390
npm --prefix admin run test:editor -- --project=firefox-phone-390 --workers=1
npm --prefix admin run test:editor -- --grep="comparison"
```

Coverage includes touch-enabled Chromium and Firefox phone layouts, phone
landscape, tablets, laptops with
an expanded app sidebar, and desktop. Checks exercise both rail docks, scrolling
and dismissal, editor menus, nested history and translation comparisons,
scheduling, relation selection, deletion cancellation, resize transitions, and
preservation of unsaved text. Assertions check viewport bounds and whether close
controls can actually be clicked through the active overlay stack. Firefox checks
use desktop Firefox with touch and phone viewports; they do not replace a check
on physical Android Firefox.

# Dialog and sheet browser checks

The same isolated runner also includes `modal-scrolling.spec.ts`:

```sh
npm --prefix admin run test:editor -- modal-scrolling --project=desktop-short --project=phone-390 --project=phone-landscape
```

These checks exercise wheel input, Home/End/PageDown, Tab focus containment,
and Chromium touch swipes sent through the browser's input system. They cover
organization creation and duplication, native required-field validation and
Enter submission, failure retention, fixed headers/footers, nested sheet selects,
long import confirmations, tabbed role editing, and appearance iframe scrolling.
The form submission failure and long import warnings are mocked locally; the
checks do not create organizations or import content. The `desktop-short` project
uses 1280 × 500 to cover the original clipping failure.

Touch checks use Chromium's touch input emulation. They do not replace a physical
phone check, particularly for a software keyboard or a browser's collapsing bars.

The modal suite also covers diagonal pixel input in provider, webhook, and API
key forms, including expanded switch hit targets, styled checkboxes, and native
checkboxes. Run `--project=firefox-desktop-short` for a short Firefox desktop.
These checks catch unwanted horizontal panning; they do not measure the subjective
feel of a physical touchpad or its OS momentum settings.
