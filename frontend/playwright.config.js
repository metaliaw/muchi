import { defineConfig, devices } from '@playwright/test'

// Las pruebas E2E levantan el BFF real con una API falsa detrás (e2e/fake_bff.py)
// y el front de Vite, que reenvía /api a ese BFF igual que en desarrollo.
const python = process.env.PYTHON || 'python3'

export default defineConfig({
  testDir: './e2e',
  testMatch: '**/*.e2e.js',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: [
    ['list'],
    ['junit', { outputFile: '../reports/junit-e2e.xml' }],
    ['html', { outputFolder: '../reports/playwright-report', open: 'never' }],
  ],
  use: {
    baseURL: 'http://127.0.0.1:5174',
    locale: 'en-US',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'escritorio', use: { ...devices['Desktop Chrome'] } },
    { name: 'celular', use: { ...devices['Pixel 7'] } },
  ],
  webServer: [
    {
      command: `${python} e2e/fake_bff.py`,
      url: 'http://127.0.0.1:8000/api/config',
      reuseExistingServer: !process.env.CI,
      env: {
        MUCHI_ENV: 'development',
        MUCHI_API_URL: 'http://127.0.0.1:9',
        MUCHI_API_TOKEN: 'e2e-dummy-token',
        PYTHONPATH: '../bff',
      },
    },
    {
      command: 'npm run dev',
      url: 'http://127.0.0.1:5174',
      reuseExistingServer: !process.env.CI,
    },
  ],
})
