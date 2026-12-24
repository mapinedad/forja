import { defineConfig } from "@playwright/test";

// En este repositorio la CI instala Chromium de Playwright. En local puedes usar tu Chrome con FORJA_CHROME=1.
export default defineConfig({
  testDir: "tests/e2e",
  timeout: 120_000,
  retries: process.env.CI ? 1 : 0,
  reporter: [["list"]],
  use: {
    baseURL: "http://127.0.0.1:4173",
    ...(process.env.FORJA_CHROME ? { channel: "chrome" } : {}),
  },
  webServer: { command: "node scripts/servir.mjs 4173", url: "http://127.0.0.1:4173/", reuseExistingServer: !process.env.CI },
});
