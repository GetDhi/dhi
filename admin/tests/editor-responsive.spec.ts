import { test, expect, type Page, type Locator } from "@playwright/test";
import { readFileSync } from "node:fs";
import path from "node:path";

let editorPath: string;
test.beforeAll(() => {
  const { entryId } = JSON.parse(readFileSync(path.join(process.env.DHI_EDITOR_TEST_DIR!, "fixture.json"), "utf8"));
  editorPath = `/admin/content/posts/${entryId}`;
});
const sheet = (page: Page) => page.locator('[data-slot="sheet-content"]');
const dialog = (page: Page) => page.locator('[data-slot="dialog-content"]');
const header = (page: Page) => page.getByRole("region", { name: "Entry editor header", exact: true });
const dock = (page: Page, side: "left" | "right") => page.getByRole("region", { name: "Editor rail docks", exact: true })
  .getByRole("complementary", { name: side === "left" ? "Editor navigation dock" : "Editor utility dock", exact: true });

async function pageFits(page: Page) {
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
}
async function fits(page: Page, element: Locator) {
  await expect(element).toBeVisible();
  await expect.poll(() => element.evaluate(el => {
    const r = el.getBoundingClientRect();
    return r.left >= -1 && r.right <= innerWidth + 1 && r.top >= -1 && r.bottom <= innerHeight + 1 && el.scrollWidth <= el.clientWidth + 1;
  })).toBe(true);
  await pageFits(page);
}
async function reachable(element: Locator) {
  await expect(element).toBeVisible();
  await expect.poll(() => element.evaluate(el => {
    const r = el.getBoundingClientRect();
    const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
    return !!hit && el.contains(hit);
  })).toBe(true);
}
async function tap(page: Page, x: number, y: number) {
  if (test.info().project.use.hasTouch) await page.touchscreen.tap(x, y);
  else await page.mouse.click(x, y);
}
async function compact(page: Page) { return await page.getByRole("region", { name: "Editor rail docks", exact: true }).count() > 0; }
async function openRail(page: Page, name: string, side: "left" | "right" = "right") {
  const container = await compact(page) ? dock(page, side) : page.getByRole("complementary", { name: side === "left" ? "Editor navigation dock" : "Editor utility dock", exact: true });
  const button = container.getByRole("button", { name, exact: true });
  if (test.info().project.use.hasTouch) await button.tap();
  else await button.click();
}

const pageErrors = new WeakMap<Page, string[]>();
test.afterEach(async ({ page }) => {
  expect(pageErrors.get(page) ?? [], "browser runtime errors").toEqual([]);
});

// Each test starts with a fresh context, preserving only the isolated demo login.
test.beforeEach(async ({ page }) => {
  const errors: string[] = [];
  pageErrors.set(page, errors);
  page.on("pageerror", error => errors.push(error.message));
  await page.addInitScript(() => localStorage.setItem("dhi:tour-dismissed", "true"));
  await page.goto(editorPath);
  await expect(header(page).getByRole("button", { name: "Actions", exact: true })).toBeVisible();
  await expect(page.locator("#field-section-title input")).toBeVisible();
});

for (const [name, side] of [
  ["Entry outline", "left"], ["Locale list", "left"], ["Workflow", "right"],
  ["Entry details", "right"], ["Comment settings", "right"],
  ["Version history", "right"], ["Localization workspace", "right"],
] as const) {
  test(`${name} stays in bounds and has a reachable close control`, async ({ page }) => {
    await openRail(page, name, side);
    if (await compact(page)) {
      await fits(page, sheet(page));
      const close = sheet(page).getByRole("button", { name: "Close", exact: true });
      await reachable(close);
      await sheet(page).locator('.overflow-y-auto').last().evaluate(el => { el.scrollTop = el.scrollHeight; });
      await reachable(close);
      await close.click();
      await expect(sheet(page)).toHaveCount(0);
      if (name === "Localization workspace") {
        await page.getByRole("button", { name: "Back to entry", exact: true }).click();
      }
      await expect(header(page).getByRole("button", { name: "Actions", exact: true })).toBeEnabled();
    } else {
      await pageFits(page);
      const rail = page.locator(side === "left" ? "#entry-editor-left-rail" : "#entry-editor-right-rail");
      await expect(rail).toBeVisible();
      await expect.poll(() => rail.evaluate(el => el.scrollWidth <= el.clientWidth + 1)).toBe(true);
      await openRail(page, name, side);
    }
  });
}

test("one outside click or Escape dismisses a rail and restores the editor", async ({ page }) => {
  test.skip(!await compact(page), "Desktop rails are inline");
  await openRail(page, "Workflow");
  const box = await sheet(page).boundingBox();
  if (box && box.x > 10) await tap(page, 4, Math.min(150, page.viewportSize()!.height / 2));
  else await page.keyboard.press("Escape");
  await expect(sheet(page)).toHaveCount(0);
  await page.locator("#field-section-title input").fill("Unsaved text survives reopening a drawer");
  await openRail(page, "Entry details");
  await sheet(page).getByRole("button", { name: "Close", exact: true }).click();
  await expect(page.locator("#field-section-title input")).toHaveValue("Unsaved text survives reopening a drawer");
  await expect.poll(() => page.evaluate(() => getComputedStyle(document.body).pointerEvents)).not.toBe("none");
});

test("publishing, entry, and language menus fit without shifting the page", async ({ page }) => {
  await expect(header(page).locator("button button")).toHaveCount(0);
  for (const name of ["Actions", "Entry actions", "Entry language"]) {
    await header(page).getByRole("button", { name, exact: true }).click();
    const menu = page.locator('[data-slot="dropdown-menu-content"]');
    await fits(page, menu);
    await page.keyboard.press("Escape");
    await expect(menu).toHaveCount(0);
    await pageFits(page);
  }
});

test("history comparison is above its rail, can scroll, and dismisses one layer at a time", async ({ page }) => {
  await page.locator("#field-section-title input").fill("A changed draft for comparison");
  await openRail(page, "Version history");
  await page.getByRole("button", { name: "Compare with current draft", exact: true }).click();
  const comparison = dialog(page);
  await fits(page, comparison);
  await reachable(comparison.getByRole("button", { name: "Close", exact: true }));
  await comparison.locator('[data-slot="dialog-body"]').evaluate(el => { el.scrollTop = el.scrollHeight; });
  await reachable(comparison.getByRole("button", { name: "Close", exact: true }));
  await comparison.locator('[data-slot="dialog-body"]').evaluate(el => { el.scrollTop = 0; });
  await tap(page, 4, page.viewportSize()!.height / 2);
  await expect(comparison).toHaveCount(0);
  if (await compact(page)) {
    await expect(sheet(page)).toBeVisible();
    await sheet(page).getByRole("button", { name: "Close", exact: true }).click();
  }
  await expect(page.locator("#field-section-title input")).toHaveValue("A changed draft for comparison");
});

test("translation comparison and its locale selector stay above the localization rail", async ({ page }) => {
  await openRail(page, "Localization workspace");
  await page.getByRole("button", { name: "Compare with another locale", exact: true }).click();
  await fits(page, dialog(page));
  await reachable(dialog(page).getByRole("button", { name: "Close", exact: true }).last());
  await dialog(page).getByLabel("Compare locale", { exact: true }).click();
  const options = page.locator('[data-slot="select-content"]');
  await fits(page, options);
  await page.getByRole("option", { name: /Español/ }).click();
  await expect(options).toHaveCount(0);
  await tap(page, 4, page.viewportSize()!.height / 2);
  await expect(dialog(page)).toHaveCount(0);
  if (await compact(page)) {
    await expect(sheet(page)).toBeVisible();
    await sheet(page).getByRole("button", { name: "Close", exact: true }).click();
  }
  await pageFits(page);
});

test("outline navigation closes the compact drawer and leaves the canvas usable", async ({ page }) => {
  test.skip(!await compact(page), "Desktop outline stays inline");
  await openRail(page, "Entry outline", "left");
  await sheet(page).getByRole("button", { name: "Title", exact: true }).click();
  await expect(sheet(page)).toHaveCount(0);
  await expect(page.locator("#field-section-title input")).toBeInViewport();
  await pageFits(page);
});

test("schedule, delete confirmation, and relation picker remain dismissible", async ({ page }) => {
  await header(page).getByRole("button", { name: "Actions", exact: true }).click();
  await page.getByRole("menuitem", { name: "Schedule…", exact: true }).click();
  await expect(page.getByLabel("Publication date and time", { exact: true })).toBeVisible();
  if (await compact(page)) {
    await fits(page, sheet(page));
    await sheet(page).getByRole("button", { name: "Close", exact: true }).click();
  }
  await header(page).getByRole("button", { name: "Entry actions", exact: true }).click();
  await page.getByRole("menuitem", { name: "Delete entry", exact: true }).click();
  const alert = page.locator('[data-slot="alert-dialog-content"]');
  await fits(page, alert);
  await alert.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(alert).toHaveCount(0);
  await page.locator("#field-section-reference_link").getByRole("button", { name: "Change selection", exact: true }).click();
  await fits(page, dialog(page));
  await reachable(dialog(page).getByRole("button", { name: "Close", exact: true }));
  await page.keyboard.press("Escape");
  await expect(dialog(page)).toHaveCount(0);
  await pageFits(page);
});

test("resizing an open drawer releases its modal overlay", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await openRail(page, "Workflow");
  await expect(sheet(page)).toBeVisible();
  await page.setViewportSize({ width: 1440, height: 900 });
  await expect(sheet(page)).toHaveCount(0);
  await expect(page.locator('[data-slot="sheet-overlay"]')).toHaveCount(0);
  await pageFits(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(sheet(page)).toHaveCount(0);
  await header(page).getByRole("button", { name: "Actions", exact: true }).click();
  await fits(page, page.locator('[data-slot="dropdown-menu-content"]'));
});


test("selected locale comparison has an exit and preserves the unsaved draft", async ({ page }) => {
  await page.locator("#field-section-title input").fill("Keep this unsaved title during comparison");
  await page.locator("#field-section-body").scrollIntoViewIfNeeded();
  await openRail(page, "Localization workspace");
  await page.getByRole("button", { name: "Compare with another locale", exact: true }).click();
  await dialog(page).getByLabel("Compare locale", { exact: true }).click();
  await page.getByRole("option", { name: /Español/ }).click();
  await dialog(page).getByRole("button", { name: "Compare with Español", exact: true }).click();
  await expect(dialog(page)).toHaveCount(0);
  if (await compact(page)) await expect(sheet(page)).toHaveCount(0);
  await expect(page.locator("#entry-editor-main").getByText("· Español · read-only", { exact: true })).toBeVisible();
  const back = page.getByRole("button", { name: "Back to entry", exact: true });
  await reachable(back);
  await back.click();
  await expect(page.locator("#field-section-title input")).toHaveValue("Keep this unsaved title during comparison");
  await pageFits(page);
});

test("media selection from the details rail opens above the rail", async ({ page }) => {
  await openRail(page, "Entry details");
  await page.locator("#field-section-hero_image").getByRole("button", { name: "Replace media", exact: true }).click();
  await expect(dialog(page).getByRole("heading", { name: "Select asset", exact: true })).toBeVisible();
  await fits(page, dialog(page));
  await reachable(dialog(page).getByRole("button", { name: "Close", exact: true }));
  await tap(page, 4, page.viewportSize()!.height / 2);
  await expect(dialog(page)).toHaveCount(0);
  if (await compact(page)) {
    await expect(sheet(page)).toBeVisible();
    await sheet(page).getByRole("button", { name: "Close", exact: true }).click();
  }
  await pageFits(page);
});

test("RTL language switching leaves the editor and menus usable", async ({ page }) => {
  page.on("dialog", event => event.accept());
  await header(page).getByRole("button", { name: "Entry language", exact: true }).click();
  await page.getByRole("menuitem", { name: /العربية/ }).click();
  await expect(page.locator("#field-section-title input")).toHaveAttribute("dir", "rtl");
  await pageFits(page);
  await header(page).getByRole("button", { name: "Actions", exact: true }).click();
  await fits(page, page.locator('[data-slot="dropdown-menu-content"]'));
});

test("rich-text insert popovers close before opening the composer dialog", async ({ page }) => {
  const body = page.locator("#field-section-body");
  await expect(body.locator("button button")).toHaveCount(0);
  await body.getByRole("button", { name: "Insert", exact: true }).click();
  const popover = page.locator('[data-slot="popover-content"]');
  await fits(page, popover);
  await popover.getByRole("button", { name: "Insert embed", exact: true }).click();
  await expect(popover).toHaveCount(0);
  await expect(dialog(page).getByRole("heading", { name: "Insert embed", exact: true })).toBeVisible();
  await fits(page, dialog(page));
  await reachable(dialog(page).getByRole("button", { name: "Close", exact: true }));
  await dialog(page).getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(dialog(page)).toHaveCount(0);
  await pageFits(page);
});
