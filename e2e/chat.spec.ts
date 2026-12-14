import { expect, test, type Page } from '@playwright/test';
import { createWorkspace, email, signUp } from './support';

const send = async (page: Page, text: string) => {
    await page.getByPlaceholder(/^Mensagem em/).fill(text);
    await page.getByPlaceholder(/^Mensagem em/).press('Enter');
};

/** Opens path once the page's subscription to the conversation went through. */
const openLive = async (page: Page, path: string) => {
    const subscribed = page.waitForResponse(
        (r) => r.url().endsWith('/broadcasting/auth') && !!r.request().postData()?.includes('conversations'),
    );
    await page.goto(path);
    expect((await subscribed).ok()).toBe(true);
};

// One account in two tabs: new accounts would run into the sign-up limit (5 a minute per IP).
test('a message from one tab shows up in the other without a reload, and offline ones wait in the queue', async ({
    page,
    context,
}) => {
    await signUp(page, 'Ana Souza', email('ana'));
    await createWorkspace(page, 'Rede Norte');
    await expect(page).toHaveURL(/\/w\/rede-norte\/c\/\d+$/);
    const geral = new URL(page.url()).pathname;
    const other = await context.newPage();
    await openLive(other, geral);
    await openLive(page, geral);

    await send(page, 'Bom dia, pessoal');
    await expect(other.getByRole('log').getByText('Bom dia, pessoal')).toBeVisible();
    await expect(page.getByRole('log').getByText('Bom dia, pessoal')).toHaveCount(1);

    await context.setOffline(true);
    await send(page, 'Chegando no pátio');
    await expect(page.getByText('Na fila, sai quando a conexão voltar')).toBeVisible();
    await expect(page.getByText('1 na fila')).toBeVisible();

    await context.setOffline(false);
    await expect(page.getByText('Na fila, sai quando a conexão voltar')).toBeHidden();
    await expect(other.getByRole('log').getByText('Chegando no pátio')).toHaveCount(1);
    await page.reload();
    await expect(page.getByRole('log').getByText('Chegando no pátio')).toHaveCount(1);
});
