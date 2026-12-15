import { expect, test } from '@playwright/test';
import { codeFor, createWorkspace, email, logIn, signUp } from './support';

test('a new account creates a workspace and lands in #geral', async ({ page }) => {
    await signUp(page, 'Ana Souza', email('ana'));
    await expect(page).toHaveURL(/\/home$/);
    await page.getByRole('link', { name: 'Criar workspace' }).click();
    await expect(page).toHaveURL(/\/onboarding\/workspace$/);

    await createWorkspace(page, 'Atlas Logística');

    await expect(page).toHaveURL(/\/w\/atlas-logistica\/c\/\d+$/);
    await expect(
        page.getByRole('navigation', { name: 'Workspaces' }).getByRole('button', { name: 'Atlas Logística' }),
    ).toBeVisible();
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
    await expect(laptop).toHaveURL(/\/w\/frota-sul$/);

    await laptop.getByRole('button', { name: 'Conta e configurações' }).click();
    await laptop.getByRole('menuitem', { name: 'Sair' }).click();
    await expect(laptop).toHaveURL(/\/login$/);

    await logIn(laptop, address);
    await expect(laptop).toHaveURL(/\/w\/frota-sul$/);
});
