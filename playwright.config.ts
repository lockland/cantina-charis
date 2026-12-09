import { defineConfig, devices } from "@playwright/test"

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  forbidOnly: Boolean(process.env.CI),
  retries: process.env.CI ? 1 : 0,
  reporter: [["list"], ["html", { open: "never", outputFolder: "e2e/report" }]],
  outputDir: "e2e/test-results",
  use: {
    baseURL: "http://127.0.0.1:5173",
    httpCredentials: { username: "admin", password: "" },
    trace: "on-first-retry",
    screenshot: "only-on-failure",
    video: "off",
  },
  projects: [
    {
      name: "chrome",
      use: { ...devices["Desktop Chrome"], channel: "chrome" },
    },
  ],
  webServer: [
    {
      command:
        'cd server && ADMIN_PASSWORD= VIEWER_PASSWORD= SESSION_SECRET=e2e-secret API_PORT=8080 go run ./main.go',
      url: "http://127.0.0.1:8080/api/auth/me",
      reuseExistingServer: true,
      timeout: 120_000,
    },
    {
      command: "cd client && yarn dev --host 127.0.0.1 --port 5173",
      url: "http://127.0.0.1:5173",
      reuseExistingServer: true,
      timeout: 120_000,
    },
  ],
})