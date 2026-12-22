/// <reference types="node" />
import { execSync } from 'node:child_process';
import { createHmac } from 'node:crypto';
import { expect, type Browser, type BrowserContext, type Page } from '@playwright/test';

const mailpit = process.env.MAILPIT_URL ?? 'http://127.0.0.1:8025';
const run = Date.now().toString(36);
let taken = 0;
/** Who signed up in each page. */
const accounts = new WeakMap<Page, string>();
let superadmin: Awaited<ReturnType<BrowserContext['storageState']>> | undefined;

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
    psql("delete from cache where key like '%rate_limit:%'");
}

function psql(sql: string) {
    execSync(`docker compose exec -T postgres psql -U pauta pauta_e2e -c "${sql}"`, { stdio: 'ignore' });
}

/** Signs up and confirms the e-mail code, leaving the page wherever the app sends a new account. */
export async function signUp(page: Page, name: string, address: string) {
    accounts.set(page, address);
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

/** A browser page of the run's superadmin, who signs up the first time it is asked for. */
export async function superadminPage(browser: Browser): Promise<Page> {
    if (!superadmin) {
        const address = email('superadmin', 'pauta-e2e.com.br');
        const page = await (await browser.newContext()).newPage();
        await signUp(page, 'Equipe Pauta', address);
        psql(`update users set superadmin = true where email = '${address}'`);
        superadmin = await page.context().storageState();
        await page.context().close();
    }
    const page = await (await browser.newContext({ storageState: superadmin })).newPage();
    await page.goto('/home');
    await expect(page).toHaveURL(/\/superadmin$/);
    return page;
}

/** The superadmin creates the workspace for whoever signed up in `page`, who accepts; `invite` lists who they invite next. */
export async function createWorkspace(page: Page, name: string, invite = '') {
    const admin = accounts.get(page)!;
    const root = await superadminPage(page.context().browser()!);
    await root.getByRole('button', { name: 'Criar workspace' }).click();
    await root.getByLabel('Nome do workspace').fill(name);
    await root.getByLabel('E-mail do administrador').fill(admin);
    await root.getByRole('button', { name: 'Criar e enviar convite' }).click();
    await expect(root.getByRole('dialog')).toBeHidden();
    await root.context().close();

    await page.goto(await inviteFor(admin));
    await page.getByRole('button', { name: 'Aceitar e entrar' }).click();
    await expect(page).toHaveURL(/\/w\/[^/]+\/c\/\d+$/);
    if (!invite) return;

    const general = page.url();
    await page.goto(general.replace(/\/c\/\d+$/, '/admin'));
    await page.getByRole('button', { name: 'Convidar pessoas' }).click();
    await page.getByLabel('E-mails').fill(invite);
    await page.getByRole('button', { name: 'Enviar convites' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    await page.goto(general);
}

/** The path of the newest invite e-mailed to `address`. */
export async function inviteFor(address: string): Promise<string> {
    const link = (await lastMail(address, 'convidou você')).match(/https?:\/\/\S+\/invite\/[A-Z0-9-]+/)?.[0];
    expect(link, 'invite link in the e-mail').toBeTruthy();
    return new URL(link!).pathname;
}

/** Signs up from the invite e-mailed to `address` and enters the workspace, in a browser of their own. */
export async function joinFromInvite(browser: Browser, name: string, address: string) {
    const path = await inviteFor(address);
    const page = await (await browser.newContext()).newPage();
    await page.goto(path);
    await page.getByRole('link', { name: 'Criar conta' }).click();
    await signUp(page, name, address);
    await page.getByRole('button', { name: 'Aceitar e entrar' }).click();
    await expect(page).toHaveURL(/\/c\/\d+$/);
    return page;
}

/** The authenticator app's code for a base32 secret; `ahead` skips to a later 30 s step, as each code works once. */
export function authenticatorCode(secret: string, ahead = 0): string {
    const bits = secret.replace(/./g, (c) =>
        'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'.indexOf(c).toString(2).padStart(5, '0'),
    );
    const key = Buffer.from(bits.match(/.{8}/g)!.map((b) => parseInt(b, 2)));
    const step = Buffer.alloc(8);
    step.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30_000) + ahead));
    const mac = createHmac('sha1', key).update(step).digest();
    const code = (mac.readUInt32BE(mac[19] & 15) & 0x7fffffff) % 1_000_000;
    return String(code).padStart(6, '0');
}
