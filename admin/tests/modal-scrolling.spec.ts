import { test, expect, type Locator, type Page } from "@playwright/test";

const dialog = (page: Page) => page.locator('[data-slot="dialog-content"]');
const sheet = (page: Page) => page.locator('[data-slot="sheet-content"]');
const body = (popup: Locator, kind = "dialog") => popup.locator(`[data-slot="${kind}-body"]`);

async function reachable(element: Locator) {
  await expect(element).toBeVisible();
  await expect.poll(() => element.evaluate(el => {
    const r = el.getBoundingClientRect();
    const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
    return !!hit && el.contains(hit);
  }), "control can be hit without scrolling its ancestors").toBe(true);
}
async function fits(popup: Locator) {
  await expect.poll(() => popup.evaluate(el => el.getAnimations().some(a => a.playState === "running"))).toBe(false);
  await expect.poll(() => popup.evaluate(el => {
    const r = el.getBoundingClientRect();
    return r.top >= -1 && r.bottom <= innerHeight + 1 && r.left >= -1 && r.right <= innerWidth + 1;
  })).toBe(true);
}
async function wheel(page: Page, scroll: Locator, delta: number) {
  const r = await scroll.boundingBox();
  expect(r).not.toBeNull();
  await page.mouse.move(r!.x + r!.width / 2, r!.y + r!.height / 2);
  await page.mouse.wheel(0, delta);
  // Wheel delivery and native smooth scrolling finish asynchronously.
  await page.waitForTimeout(250);
}
async function swipe(page: Page, scroll: Locator) {
  // CDP dispatches browser touch input; changing scrollTop would miss touch-lock failures.
  const r = (await scroll.boundingBox())!;
  const session = await page.context().newCDPSession(page);
  const x = r.x + r.width - 24, start = r.y + r.height * .85, end = r.y + r.height * .15;
  try {
    await session.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [{ x, y: start }] });
    for (let i = 1; i <= 12; i++) {
      await session.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x, y: start + (end - start) * i / 12 }] });
      await page.waitForTimeout(20);
    }
    await session.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
  } finally { await session.detach(); }
}
async function atEnd(scroll: Locator) {
  await expect.poll(() => scroll.evaluate(el => el.scrollTop + el.clientHeight >= el.scrollHeight - 2)).toBe(true);
}
async function openOrganization(page: Page, action: "Create organization" | "Duplicate") {
  await page.goto("/admin/settings/organization");
  await page.getByRole("button", { name: action, exact: true }).click();
  await fits(dialog(page));
  return dialog(page);
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("dhi:tour-dismissed", "true"));
});

test("organization form keeps its footer visible and native submission/validation intact", async ({ page }) => {
  let submissions = 0;
  await page.route("**/api/v1/auth/organizations", async route => {
    if (route.request().method() !== "POST") return route.continue();
    submissions++;
    await route.fulfill({ status: 503, json: { error: "Temporary organization test failure" } });
  });
  const popup = await openOrganization(page, "Create organization");
  const footer = popup.locator('[data-slot="dialog-footer"]');
  await reachable(footer.getByRole("button", { name: "Cancel", exact: true }));
  await popup.getByLabel("Organization name", { exact: true }).fill("Scrolling test");
  await footer.getByRole("button", { name: "Create organization", exact: true }).click();
  expect(submissions).toBe(0);
  await expect(popup.getByLabel("Password for the new organization", { exact: true })).toBeFocused();
  await popup.getByLabel("Password for the new organization", { exact: true }).fill("DialogTestPassword123!");
  const confirm = popup.getByLabel("Confirm password", { exact: true });
  await confirm.fill("DialogTestPassword123!");
  await reachable(confirm);
  await confirm.press("Enter");
  await expect(popup.getByRole("alert")).toHaveText("Temporary organization test failure");
  expect(submissions).toBe(1);
  await expect(confirm).toHaveValue("DialogTestPassword123!");
  await reachable(footer.getByRole("button", { name: "Cancel", exact: true }));
  await footer.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(popup).toHaveCount(0);
});

test("long organization form scrolls with wheel and keyboard while header/footer stay fixed", async ({ page }) => {
  const popup = await openOrganization(page, "Duplicate");
  const scroll = body(popup);
  await expect.poll(() => scroll.evaluate(el => el.scrollHeight > el.clientHeight)).toBe(true);
  const initialHeader = await popup.locator('[data-slot="dialog-header"]').boundingBox();
  const initialFooter = await popup.locator('[data-slot="dialog-footer"]').boundingBox();
  const backgroundY = await page.evaluate(() => window.scrollY);
  await wheel(page, scroll, 5000);
  await atEnd(scroll);
  expect(await popup.locator('[data-slot="dialog-header"]').boundingBox()).toEqual(initialHeader);
  expect(await popup.locator('[data-slot="dialog-footer"]').boundingBox()).toEqual(initialFooter);
  await wheel(page, scroll, 5000);
  expect(await page.evaluate(() => window.scrollY)).toBe(backgroundY);
  await scroll.focus();
  await page.keyboard.press("Home");
  await page.waitForTimeout(250);
  await expect.poll(() => scroll.evaluate(el => el.scrollTop)).toBe(0);
  await page.keyboard.press("PageDown");
  await page.waitForTimeout(250);
  await expect.poll(() => scroll.evaluate(el => el.scrollTop)).toBeGreaterThan(0);
  await page.keyboard.press("End");
  await page.waitForTimeout(250);
  await atEnd(scroll);
  await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  // Focus remains trapped even after scrolling to the end.
  for (let i = 0; i < 18; i++) {
    await page.keyboard.press("Tab");
    expect(await popup.evaluate(el => el.contains(document.activeElement))).toBe(true);
  }
  await page.keyboard.press("Escape");
  await expect(popup).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Duplicate", exact: true })).toBeFocused();
});

test("long organization form responds to real touch swipes", async ({ page, browserName }) => {
  test.skip(browserName !== "chromium" || !test.info().project.use.hasTouch, "Chromium touch-input projects");
  const popup = await openOrganization(page, "Duplicate");
  const scroll = body(popup);
  await swipe(page, scroll);
  await expect.poll(() => scroll.evaluate(el => el.scrollTop)).toBeGreaterThan(0);
  for (let i = 0; i < 12; i++) {
    if (await scroll.evaluate(el => el.scrollTop + el.clientHeight >= el.scrollHeight - 2)) break;
    await swipe(page, scroll);
  }
  await atEnd(scroll);
  await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  await popup.getByRole("button", { name: "Cancel", exact: true }).tap();
  await expect(popup).toHaveCount(0);
});

test("filter sheet scrolls and nested selects dismiss one layer at a time", async ({ page }) => {
  await page.goto("/admin/content/posts");
  await expect(page.getByText("Weeknight lemon pasta", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Filters", exact: true }).click();
  const popup = sheet(page), scroll = body(popup, "sheet");
  await fits(popup);
  const select = popup.getByRole("button", { name: "All translation states", exact: true });
  await select.click();
  await expect(page.getByRole("listbox")).toBeVisible();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Escape");
  await expect(page.getByRole("listbox")).toHaveCount(0);
  await expect(popup).toBeVisible();
  await expect(select).toBeFocused();
  await scroll.focus();
  await page.keyboard.press("End");
  await page.waitForTimeout(250);
  await atEnd(scroll);
  await reachable(popup.getByRole("button", { name: "Done", exact: true }));
  if (test.info().project.use.hasTouch && test.info().project.use.browserName !== "firefox") {
    await page.keyboard.press("Home");
  await page.waitForTimeout(250);
    await swipe(page, scroll);
    if (await scroll.evaluate(el => el.scrollHeight > el.clientHeight)) {
      await expect.poll(() => scroll.evaluate(el => el.scrollTop)).toBeGreaterThan(0);
    }
  }
  await popup.getByRole("button", { name: "Done", exact: true }).click();
  await expect(popup).toHaveCount(0);
});

test("long confirmation scrolls while its title and cancellation remain reachable", async ({ page }) => {
  await page.route("**/api/v1/import/space/validate", route => route.fulfill({ json: {
    validation: { valid: false, collections: 3, entries: 100,
      warnings: Array.from({ length: 40 }, (_, i) => `Review warning ${i + 1}: example import needs attention.`), errors: [] },
  } }));
  await page.goto("/admin/settings");
  await expect(page.getByLabel("Site name", { exact: true })).toHaveValue("John's Kitchen");
  await page.getByRole("tab", { name: "Import / Export", exact: true }).click();
  await page.getByLabel("Import JSON file", { exact: true }).setInputFiles({ name: "scrolling.json", mimeType: "application/json", buffer: Buffer.from(JSON.stringify({ space: { name: "Import scrolling test", slug: "import-scrolling-test" } })) });
  await page.getByRole("button", { name: "Review import file", exact: true }).click();
  const popup = page.getByRole("alertdialog"), scroll = body(popup, "alert-dialog");
  await fits(popup);
  await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  await wheel(page, scroll, 10000);
  await atEnd(scroll);
  await reachable(popup.getByText("Review warning 40: example import needs attention.", { exact: true }));
  await scroll.focus();
  await page.keyboard.press("Home");
  await page.waitForTimeout(250);
  await expect.poll(() => scroll.evaluate(el => el.scrollTop)).toBe(0);
  await page.keyboard.press("End");
  await page.waitForTimeout(250);
  await atEnd(scroll);
  await popup.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(popup).toHaveCount(0);
});

test("tabbed role dialog preserves its scrolling panels and footer", async ({ page }) => {
  await page.goto("/admin/members/roles");
  await page.getByRole("button", { name: "New role", exact: true }).click();
  const popup = dialog(page);
  await fits(popup);
  for (const name of ["Role", "Collection access"]) {
    await popup.getByRole("tab", { name, exact: true }).click();
    const panel = popup.getByRole("tabpanel", { name, exact: true });
    await wheel(page, panel, 5000);
    await atEnd(panel);
    await panel.focus();
    await page.keyboard.press("Home");
  await page.waitForTimeout(250);
    await expect.poll(() => panel.evaluate(el => el.scrollTop)).toBe(0);
    await page.keyboard.press("End");
  await page.waitForTimeout(250);
    await atEnd(panel);
    await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  }
  await page.keyboard.press("Escape");
  await expect(popup).toHaveCount(0);
});

test("appearance preview iframe scrolls within the shared dialog shell", async ({ page }) => {
  await page.goto("/admin/settings");
  await expect(page.getByLabel("Site name", { exact: true })).toHaveValue("John's Kitchen");
  await page.getByRole("tab", { name: "Appearance", exact: true }).click();
  await page.getByRole("button", { name: "Preview", exact: true }).click();
  const popup = dialog(page);
  await fits(popup);
  const iframe = popup.locator("iframe");
  await expect(iframe).toBeVisible();
  await popup.getByRole("button", { name: "Mobile", exact: true }).click();
  const frame = await (await iframe.elementHandle())!.contentFrame();
  await expect.poll(() => frame!.evaluate(() => !!document.body && document.documentElement.scrollHeight > innerHeight)).toBe(true);
  await wheel(page, iframe, 1000);
  await expect.poll(() => frame!.evaluate(() => scrollY)).toBeGreaterThan(0);
  await reachable(popup.getByRole("button", { name: "Close", exact: true }));
  await popup.getByRole("button", { name: "Close", exact: true }).click();
  await expect(popup).toHaveCount(0);
});

async function diagonalInput(page: Page, scroll: Locator) {
  const r = (await scroll.boundingBox())!;
  await page.mouse.move(r.x + r.width / 2, r.y + Math.min(r.height / 2, 100));
  // Small pixel deltas model diagonal touchpad input. They are browser input,
  // not synthetic DOM WheelEvents or assignments to scrollTop/scrollLeft.
  for (let i = 0; i < 10; i++) {
    await page.mouse.wheel(3, 8);
    await page.waitForTimeout(16);
  }
  await expect.poll(() => scroll.evaluate(el => el.scrollLeft)).toBe(0);
  if (await scroll.evaluate(el => el.scrollHeight > el.clientHeight)) {
    await expect.poll(() => scroll.evaluate(el => el.scrollTop)).toBeGreaterThan(0);
  }
}

test("provider switch hit target does not make the form pan horizontally", async ({ page }) => {
  await page.goto("/admin/settings/security");
  await page.getByRole("tab", { name: "Sign-in providers", exact: true }).click();
  await page.getByRole("button", { name: "Configure Google", exact: true }).click();
  const popup = dialog(page), scroll = body(popup);
  await fits(popup);
  const toggle = popup.getByRole("switch", { name: "Enable provider", exact: true });
  const wasChecked = await toggle.isChecked();
  const r = (await toggle.boundingBox())!;
  // Preserve the expanded hit target inside the body, beyond the visible pill.
  await page.mouse.click(r.x - 4, r.y + r.height / 2);
  await expect(toggle).toBeChecked({ checked: !wasChecked });
  await toggle.focus();
  await page.keyboard.press("Space");
  await expect(toggle).toBeChecked({ checked: wasChecked });
  await diagonalInput(page, scroll);
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  await popup.getByRole("button", { name: "Cancel", exact: true }).click();
});

test("styled checkboxes remain usable without horizontal form panning", async ({ page }) => {
  await page.goto("/admin/automation/webhooks");
  await page.getByRole("button", { name: "New webhook", exact: true }).click();
  const popup = dialog(page), scroll = body(popup);
  await fits(popup);
  const checkbox = popup.getByRole("checkbox").first();
  const wasChecked = await checkbox.isChecked();
  await checkbox.click();
  await expect(checkbox).toBeChecked({ checked: !wasChecked });
  await checkbox.focus();
  await page.keyboard.press("Space");
  await expect(checkbox).toBeChecked({ checked: wasChecked });
  await diagonalInput(page, scroll);
  await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  await popup.getByRole("button", { name: "Cancel", exact: true }).click();
});

test("native checkboxes remain usable without horizontal form panning", async ({ page }) => {
  await page.goto("/admin/members/api-keys");
  await page.getByRole("button", { name: "New key", exact: true }).click();
  const popup = dialog(page), scroll = body(popup);
  await fits(popup);
  const checkbox = popup.getByRole("checkbox", { name: "Read only", exact: true });
  const wasChecked = await checkbox.isChecked();
  await checkbox.click();
  await expect(checkbox).toBeChecked({ checked: !wasChecked });
  await diagonalInput(page, scroll);
  await reachable(popup.getByRole("button", { name: "Cancel", exact: true }));
  await popup.getByRole("button", { name: "Cancel", exact: true }).click();
});
