import { expect, test } from '@playwright/test';
import { codeFor, createWorkspace, email, logIn, signUp, superadminPage } from './support';

test('a superadmin creates a workspace, its admin lands in #geral and the superadmin stays out', async ({
    page,
    browser,
}) => {
    await signUp(page, 'Ana Souza', email('ana'));
    await expect(page).toHaveURL(/\/home$/);
    await expect(page.getByLabel('Código do convite')).toBeVisible();
    expect((await page.request.get('/superadmin')).status()).toBe(403);

    await createWorkspace(page, 'Atlas Logística');

    await expect(page).toHaveURL(/\/w\/atlas-logistica\/c\/\d+$/);
    await expect(
        page.getByRole('navigation', { name: 'Workspaces' }).getByRole('button', { name: 'Atlas Logística' }),
    ).toBeVisible();

    const root = await superadminPage(browser);
    await expect(root.getByRole('row').filter({ hasText: 'Atlas Logística' })).toContainText('Ana Souza');
    expect((await root.request.get('/w/atlas-logistica')).status()).toBe(404);
});

test('a new device asks for a code once', async ({ page, browser }) => {
    const address = email('bruno');
    await signUp(page, 'Bruno Lima', address);
    await createWorkspace(page, 'Frota Sul');
    await expect(page).toHaveURL(/\/w\/frota-sul\//);

    const laptop = await (await browser.newContext()).newPage();
    await logIn(laptop, address);
    await expect(laptop).toHaveURL(/\/verify$/);
    await laptop.getByLabel('Dígito 1').fill(await codeFor(address, 'dispositivo novo'));
    await expect(laptop).toHaveURL(/\/w\/frota-sul(\/|$)/);

    await laptop.getByRole('button', { name: 'Conta e configurações' }).click();
    await laptop.getByRole('menuitem', { name: 'Sair' }).click();
    await expect(laptop).toHaveURL(/\/login$/);
    await expect(laptop.getByRole('img', { name: 'Frota Sul' })).toBeVisible();

    await logIn(laptop, address);
    await expect(laptop).toHaveURL(/\/w\/frota-sul(\/|$)/);
});
