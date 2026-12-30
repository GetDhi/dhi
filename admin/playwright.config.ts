import { defineConfig } from "@playwright/test";
import { existsSync } from "node:fs";
import path from "node:path";

const baseURL = process.env.DHI_EDITOR_TEST_URL;
const runDir = process.env.DHI_EDITOR_TEST_DIR;
if (!baseURL || !runDir) {
  throw new Error("Run npm run test:editor to create an isolated database and test server.");
}
const executablePath = process.env.DHI_EDITOR_CHROMIUM_PATH ??
  (existsSync("/usr/bin/google-chrome") ? "/usr/bin/google-chrome" : undefined);

export default defineConfig({
  testDir: "./tests",
  testMatch: ["editor-responsive.spec.ts", "modal-scrolling.spec.ts"],
  globalSetup: "./tests/editor-setup.ts",
  outputDir: path.join(runDir, "artifacts"),
  timeout: 90_000,
  expect: { timeout: 20_000 },
  workers: 2,
  reporter: "list",
  use: {
    baseURL,
    storageState: path.join(runDir, "auth.json"),
    timezoneId: "America/Los_Angeles",
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
  projects: [
    ...[
      { name: "phone-320", use: { viewport: { width: 320, height: 740 }, isMobile: true, hasTouch: true } },
      { name: "phone-390", use: { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true } },
      { name: "phone-landscape", use: { viewport: { width: 844, height: 390 }, isMobile: true, hasTouch: true } },
      { name: "tablet-768", use: { viewport: { width: 768, height: 1024 }, hasTouch: true } },
      { name: "desktop-short", use: { viewport: { width: 1280, height: 500 } } },
      { name: "laptop-1024", use: { viewport: { width: 1024, height: 768 } } },
      { name: "laptop-1280", use: { viewport: { width: 1280, height: 800 } } },
      { name: "desktop-1440", use: { viewport: { width: 1440, height: 900 } } },
    ].map(project => ({ ...project, use: { ...project.use, launchOptions: { executablePath } } })),
    { name: "firefox-desktop-short", use: { browserName: "firefox" as const, viewport: { width: 1280, height: 500 } } },
    { name: "firefox-phone-390", use: { browserName: "firefox" as const, viewport: { width: 390, height: 844 }, hasTouch: true } },
    { name: "firefox-landscape", use: { browserName: "firefox" as const, viewport: { width: 844, height: 390 }, hasTouch: true } },
  ],
});
