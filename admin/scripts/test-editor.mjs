import { spawn, execFileSync } from "node:child_process";
import { mkdtemp, rm, open } from "node:fs/promises";
import { randomUUID } from "node:crypto";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
const admin = path.join(root, "admin");
const runDir = await mkdtemp(path.join(tmpdir(), "dhi-editor-browser-"));
const container = `dhi-editor-browser-${randomUUID().slice(0, 12)}`;
let backend;
let activeCommand;
let interrupted = false;
for (const signal of ["SIGINT", "SIGTERM"]) {
  process.once(signal, () => {
    interrupted = true;
    activeCommand?.kill(signal);
    backend?.kill("SIGTERM");
  });
}
let containerCreated = false;
let success = false;
const delay = ms => new Promise(resolve => setTimeout(resolve, ms));
function run(command, args, options = {}) {
  return new Promise((resolve, reject) => {
    if (interrupted) return reject(new Error("Editor test run interrupted"));
    const child = spawn(command, args, { cwd: root, stdio: "inherit", ...options });
    activeCommand = child;
    child.once("error", reject);
    child.once("exit", code => {
      if (activeCommand === child) activeCommand = undefined;
      code === 0 ? resolve() : reject(new Error(`${command} exited with ${code}`));
    });
  });
}
async function unusedPort() {
  const server = createServer();
  await new Promise((resolve, reject) => { server.once("error", reject); server.listen(0, "127.0.0.1", resolve); });
  const port = server.address().port;
  await new Promise(resolve => server.close(resolve));
  return port;
}
try {
  await run("npm", ["run", "build"], { cwd: admin });
  const binary = path.join(runDir, "dhi");
  await run("go", ["build", "-o", binary, "./cmd/cms"]);
  await run("docker", ["run", "--detach", "--rm", "--name", container,
    "-e", "POSTGRES_DB=dhi", "-e", "POSTGRES_PASSWORD=editor-browser-test-only",
    "-p", "127.0.0.1::5432", "postgres:16"]);
  containerCreated = true;
  let databaseReady = false;
  for (let i = 0; i < 60; i++) {
    if (interrupted) throw new Error("Editor test run interrupted");
    try { execFileSync("docker", ["exec", container, "pg_isready", "-h", "127.0.0.1", "-U", "postgres", "-d", "dhi"], { stdio: "ignore" }); databaseReady = true; break; }
    catch { await delay(500); }
  }
  if (!databaseReady) throw new Error("Temporary PostgreSQL did not become ready");
  const mapping = execFileSync("docker", ["port", container, "5432/tcp"], { encoding: "utf8" }).trim();
  const match = /^127\.0\.0\.1:(\d+)$/.exec(mapping);
  if (!match) throw new Error("Unexpected temporary database port mapping");
  const httpPort = await unusedPort();
  const baseURL = `http://127.0.0.1:${httpPort}`;
  // Explicit settings prevent this runner from using local configuration/data.
  const env = { ...process.env,
    DHI_DATABASE_URL: `postgres://postgres:editor-browser-test-only@127.0.0.1:${match[1]}/dhi?sslmode=disable`,
    DHI_ASSETS_LOCAL_DIR: path.join(runDir, "uploads"),
    DHI_EXTENSIONS_DIR: path.join(runDir, "extensions"),
    DHI_APP_SECRET_KEY: "isolated-editor-browser-test-secret-key",
    DHI_HTTP_HOST: "127.0.0.1", DHI_HTTP_PORT: String(httpPort),
    DHI_DEMO_ENABLED: "true", DHI_EDITOR_TEST_URL: baseURL, DHI_EDITOR_TEST_DIR: runDir,
  };
  await run(binary, ["-seed-demo"], { env });
  const log = await open(path.join(runDir, "server.log"), "w");
  backend = spawn(binary, [], { cwd: root, env, stdio: ["ignore", log.fd, log.fd] });
  await log.close();
  let ready = false;
  for (let i = 0; i < 60; i++) {
    if (interrupted) throw new Error("Editor test run interrupted");
    try { const response = await fetch(`${baseURL}/health`, { signal: AbortSignal.timeout(1000) }); if (response.ok) { ready = true; break; } }
    catch { /* Server is starting. */ }
    if (backend.exitCode !== null) break;
    await delay(500);
  }
  if (!ready) throw new Error(`Temporary app did not start; inspect ${runDir}/server.log`);
  await run(process.execPath, [path.join(admin, "node_modules/@playwright/test/cli.js"), "test", ...process.argv.slice(2)], { cwd: admin, env });
  success = true;
} catch (error) {
  console.error(error.message);
  console.error(`Browser traces, screenshots, and server log: ${runDir}`);
  process.exitCode = 1;
} finally {
  if (backend && backend.exitCode === null && backend.signalCode === null) {
    const stopped = new Promise(resolve => backend.once("exit", resolve));
    backend.kill("SIGTERM");
    await stopped;
  }
  if (containerCreated) {
    try { execFileSync("docker", ["rm", "-f", "-v", container], { stdio: "ignore" }); }
    catch { console.error(`Remove the temporary test container manually: ${container}`); }
  }
  if (success) await rm(runDir, { recursive: true, force: true });
}
