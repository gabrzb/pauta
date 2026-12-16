/// <reference types="node" />
import { execSync } from 'node:child_process';
import { expect, type Browser, type Page } from '@playwright/test';

const mailpit = process.env.MAILPIT_URL ?? 'http://127.0.0.1:8025';
const run = Date.now().toString(36);
let taken = 0;

/** An e-mail address nobody used before, so Mailpit never answers with an old message. */
export const email = (name: string, domain = 'atlas-e2e.com.br') => `${name}.${run}.${++taken}@${domain}`;

export const password = 'senha-forte-e2e';

/** The text of the newest e-mail to `to` whose subject contains `subject`, waiting for it to arrive. */
export async function lastMail(to: string, subject: string): Promise<string> {
    let id = '';
    await expect
        .poll(
            async () => {
                const res = await fetch(
                    `${mailpit}/api/v1/search?query=${encodeURIComponent(`to:"${to}" subject:"${subject}"`)}`,
                );
                const { messages } = (await res.json()) as { messages: { ID: string }[] };
                id = messages[0]?.ID ?? '';
                return id;
            },
            { message: `e-mail "${subject}" to ${to}` },
        )
        .not.toBe('');
    const res = await fetch(`${mailpit}/api/v1/message/${id}`);
    return ((await res.json()) as { Text: string }).Text;
}

export async function codeFor(to: string, subject: string): Promise<string> {
    const code = (await lastMail(to, subject)).match(/\b\d{6}\b/)?.[0];
    expect(code, `6-digit code in the e-mail to ${to}`).toBeTruthy();
    return code!;
}

/**
 * Clears the e2e database's rate limits: every flow signs up from the same IP, and the
 * sign-up limit (5 a minute) would otherwise turn the sixth account of a run away.
 */
function resetRateLimits() {
    execSync(
        `docker compose exec -T postgres psql -U pauta pauta_e2e -c "delete from cache where key like '%rate_limit:%'"`,
        { stdio: 'ignore' },
    );
}

/** Signs up and confirms the e-mail code, leaving the page wherever the app sends a new account. */
export async function signUp(page: Page, name: string, address: string) {
    resetRateLimits();
    await page.goto('/signup');
    await page.getByLabel('Nome completo').fill(name);
    await page.getByLabel('E-mail de trabalho').fill(address);
    await page.getByLabel('Senha').fill(password);
    await page.getByRole('button', { name: 'Criar conta' }).click();
    await expect(page).toHaveURL(/\/verify$/);
    await page.getByLabel('Dígito 1').fill(await codeFor(address, 'código de verificação'));
    await expect(page).not.toHaveURL(/\/verify$/);
}

export async function logIn(page: Page, address: string) {
    await page.goto('/login');
    await page.getByLabel('E-mail').fill(address);
    await page.getByLabel('Senha').fill(password);
    await page.getByRole('button', { name: 'Entrar', exact: true }).click();
}

/** Goes through the three onboarding steps; `invite` fills the last one. */
export async function createWorkspace(page: Page, name: string, invite = '') {
    await page.goto('/onboarding/workspace');
    await page.getByLabel('Nome do workspace').fill(name);
    await page.getByRole('button', { name: 'Continuar' }).click();
    await page.getByRole('button', { name: 'Continuar' }).click();
    await page.getByLabel('E-mails, separados por vírgula').fill(invite);
    await page.getByRole('button', { name: invite ? 'Enviar convites e abrir' : 'Abrir workspace' }).click();
}

/** Signs up from the invite e-mailed to `address` and enters the workspace, in a browser of their own. */
export async function joinFromInvite(browser: Browser, name: string, address: string) {
    const link = (await lastMail(address, 'convidou você')).match(/https?:\/\/\S+\/invite\/[A-Z0-9-]+/)?.[0];
    expect(link, 'invite link in the e-mail').toBeTruthy();
    const page = await (await browser.newContext()).newPage();
    await page.goto(new URL(link!).pathname);
    await page.getByRole('link', { name: 'Criar conta' }).click();
    await signUp(page, name, address);
    await page.getByRole('button', { name: 'Aceitar e entrar' }).click();
    await expect(page).toHaveURL(/\/c\/\d+$/);
    return page;
}
