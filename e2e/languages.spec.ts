import { expect, test } from '@playwright/test';
import { createWorkspace, email, signUp, superadminPage } from './support';

test('a person picks their language, and the superadmin picks the one for everyone else', async ({ page, browser }) => {
    await signUp(page, 'Ana Prado', email('ana'));
    await createWorkspace(page, `Idiomas ${Date.now().toString(36)}`);
    await page.goto(page.url().replace(/\/c\/\d+$/, '/preferences'));
    await page.getByLabel('Idioma').selectOption('es');
    await expect(page.getByRole('heading', { name: 'Preferencias' })).toBeVisible();
    await expect(page.locator('html')).toHaveAttribute('lang', 'es');

    const root = await superadminPage(browser);
    const guest = await (await browser.newContext()).newPage();
    try {
        await root.goto('/superadmin/settings');
        await root.getByRole('main').getByLabel('Idioma').selectOption('en');
        await root.getByRole('button', { name: 'Salvar alterações' }).click();
        await expect(root.getByRole('button', { name: 'Save changes' })).toBeVisible();

        await guest.goto('/login');
        await expect(guest).toHaveTitle(/^Log in to your workspace/);
        await guest.getByLabel('Language').selectOption('pt');
        await expect(guest.getByRole('button', { name: 'Entrar', exact: true })).toBeVisible();
        await guest.reload();
        await expect(guest.getByRole('button', { name: 'Entrar', exact: true })).toBeVisible();

        await page.reload();
        await expect(page.getByRole('heading', { name: 'Preferencias' })).toBeVisible();
        await page.getByLabel('Idioma').selectOption('');
        await expect(page.getByRole('heading', { name: 'Preferences' })).toBeVisible();
    } finally {
        await root.goto('/superadmin/settings');
        await root
            .getByRole('main')
            .getByLabel(/Idioma|Language/)
            .selectOption('pt');
        await root.getByRole('button', { name: /Salvar alterações|Save changes/ }).click();
        await expect(root.getByRole('button', { name: 'Salvar alterações' })).toBeVisible();
        await root.context().close();
        await guest.context().close();
    }
});
