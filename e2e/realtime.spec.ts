import { expect, test, type Page } from '@playwright/test';
import { createWorkspace, email, inviteFor, joinFromInvite, signUp } from './support';

interface Stubbed {
    away: boolean;
    told: string[];
}

const stub = (page: Page) =>
    page.addInitScript(() => {
        const w = window as unknown as Stubbed;
        Object.assign(w, { away: false, told: [] });
        // Out of the quiet hours, whenever the test runs.
        Date.prototype.toTimeString = () => '12:00:00';
        Object.defineProperty(document, 'hidden', { get: () => w.away });
        window.Notification = class {
            static permission = 'granted';
            constructor(title: string) {
                w.told.push(title);
            }
        } as never;
    });

const setAway = (page: Page, away: boolean) =>
    page.evaluate((away) => {
        (window as unknown as Stubbed).away = away;
        document.dispatchEvent(new Event('visibilitychange'));
    }, away);

const told = (page: Page) => page.evaluate(() => (window as unknown as Stubbed).told);

const listen = async (page: Page, path: string) => {
    const channels = ['users', 'conversations'].map((name) =>
        page.waitForResponse((r) => r.url().endsWith('/broadcasting/auth') && !!r.request().postData()?.includes(name)),
    );
    await page.goto(path);
    await Promise.all(channels);
    await page.waitForTimeout(300);
};

const send = async (page: Page, text: string) => {
    await page.getByPlaceholder(/^Mensagem (em|para)/).fill(text);
    await page.getByPlaceholder(/^Mensagem (em|para)/).press('Enter');
    await expect(page.getByRole('log').getByText(text)).toBeVisible();
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);
};

test('a hidden tab reads nothing until it shows again', async ({ page, browser }) => {
    const bruno = email('bruno');
    await signUp(page, 'Alice Prado', email('alice'));
    await createWorkspace(page, 'Patio Norte', bruno);
    const general = new URL(page.url()).pathname;
    const b = await joinFromInvite(browser, 'Bruno Reis', bruno);
    await stub(b);
    await listen(b, general);
    await setAway(b, true);

    await send(page, 'Alguém no pátio?');
    await page.waitForTimeout(1000);
    const other = await b.context().newPage();
    await other.goto('/w/patio-norte/people');
    await expect(other.getByRole('link', { name: 'geral' }).getByLabel('1 não lida')).toBeVisible();

    await setAway(b, false);
    await expect(b.getByRole('log').getByText('Alguém no pátio?')).toBeVisible();
    await other.reload();
    await expect(other.getByRole('link', { name: 'geral' })).toBeVisible();
    await expect(other.getByLabel(/não lida/)).toHaveCount(0);
});

test('only direct messages and mentions of another workspace call someone away', async ({ page, browser }) => {
    test.setTimeout(45_000);
    const alice = email('alice');
    await signUp(page, 'Alice Prado', alice);
    await createWorkspace(page, 'Patio Sul');
    const general = new URL(page.url()).pathname;
    const b = await (await browser.newContext()).newPage();
    await signUp(b, 'Bruno Reis', email('bruno'));
    await createWorkspace(b, 'Patio Leste', alice);
    await page.goto(await inviteFor(alice));
    await page.getByRole('button', { name: 'Aceitar e entrar' }).click();
    await expect(page).toHaveURL(/patio-leste\/c\/\d+$/);

    await stub(page);
    await listen(page, general);
    await setAway(page, true);

    await b.reload();
    await send(b, 'Aviso geral');
    await b.getByRole('button', { name: 'Nova mensagem', exact: true }).click();
    await b.getByRole('dialog').getByText('Alice Prado').click();
    await b.getByRole('button', { name: 'Abrir conversa' }).click();
    await expect(b.getByPlaceholder('Mensagem para Alice Prado')).toBeVisible();
    await page.waitForTimeout(1000);
    expect(await told(page)).toEqual([]);

    await send(b, 'Pode ligar?');
    await expect.poll(() => told(page)).toEqual(['Nova mensagem em Patio Leste']);
});

test('the sidebar catches up after the connection drops', async ({ page, browser }) => {
    test.setTimeout(60_000);
    const bruno = email('bruno');
    await signUp(page, 'Alice Prado', email('alice'));
    await createWorkspace(page, 'Patio Oeste', bruno);
    const b = await joinFromInvite(browser, 'Bruno Reis', bruno);
    const sockets: { close: () => Promise<void> }[] = [];
    let down = false;
    await b.routeWebSocket(/:8081/, (ws) => {
        if (down) return void ws.close();
        ws.connectToServer();
        sockets.push(ws);
    });
    await b.goto('/w/patio-oeste/people');
    await b.waitForTimeout(1500);
    down = true;
    await Promise.all(sockets.map((ws) => ws.close()));

    await send(page, 'Chegou durante a queda');
    await b.waitForTimeout(500);
    await expect(b.getByLabel(/não lida/)).toHaveCount(0);
    down = false;
    await expect(b.getByRole('link', { name: 'geral' }).getByLabel('1 não lida')).toBeVisible({ timeout: 30_000 });
});
