import { request } from "@playwright/test";
import { writeFile } from "node:fs/promises";
import path from "node:path";

export default async function setup() {
  const runDir = process.env.DHI_EDITOR_TEST_DIR!;
  const api = await request.newContext({ baseURL: process.env.DHI_EDITOR_TEST_URL });
  try {
    const login = await api.post("/api/v1/auth/demo", { data: {} });
    if (!login.ok()) throw new Error(`Demo login failed: ${login.status()}`);
    await api.storageState({ path: path.join(runDir, "auth.json") });
    const response = await api.get("/api/v1/spaces/johns-kitchen/content/posts");
    if (!response.ok()) throw new Error("Unable to load isolated editor fixtures");
    const { entries } = await response.json();
    const entry = entries.find((item: { slug: string; locale: string }) => item.slug === "weeknight-pasta" && item.locale === "en");
    if (!entry) throw new Error("English source entry is missing");
    await writeFile(path.join(runDir, "fixture.json"), JSON.stringify({ entryId: entry.id }));
  } finally {
    await api.dispose();
  }
}
