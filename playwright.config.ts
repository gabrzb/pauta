/// <reference types="node" />
import { defineConfig, devices } from '@playwright/test';

const port = Number(process.env.E2E_PORT ?? 8001);

export default defineConfig({
    testDir: 'e2e',
    // The flows share one database and the sign-up throttle (5 a minute per IP), so they run one at a time.
    workers: 1,
    retries: 0,
    timeout: 30_000,
    use: {
        baseURL: `http://127.0.0.1:${port}`,
        locale: 'pt-BR',
        trace: 'retain-on-failure',
        ...devices['Desktop Chrome'],
    },
    webServer: {
        command: 'e2e/serve.sh',
        url: `http://127.0.0.1:${port}/up`,
        timeout: 180_000,
        reuseExistingServer: false,
        env: { E2E_PORT: String(port) },
    },
});
