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

test('going back in time keeps the place, still gets new messages, and the search opens at the message', async ({
    page,
    context,
}) => {
    test.setTimeout(90_000);
    await signUp(page, 'Bia Rocha', email('bia'));
    await createWorkspace(page, 'Rede Sul');
    await expect(page).toHaveURL(/\/w\/rede-sul\/c\/\d+$/);
    const geral = new URL(page.url()).pathname;
    const log = page.getByRole('log');
    const composer = page.getByPlaceholder(/^Mensagem em/);

    // Sent as soon as typed: the draft must not come back.
    await composer.pressSequentially('Rota 1 saiu');
    await composer.press('Enter');
    await expect(log.getByText('Rota 1 saiu', { exact: true })).toBeVisible();
    await page.waitForTimeout(1200);
    await page.reload();
    await expect(composer).toHaveValue('');

    for (let i = 2; i <= 60; i++) await send(page, `Rota ${i} saiu`);
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);

    await openLive(page, geral);
    await expect(log.getByRole('article')).toHaveCount(50);
    await log.evaluate((el) => el.scrollTo(0, 0));
    await page.getByRole('button', { name: 'Mensagens anteriores' }).click();
    await expect(log.getByText('Rota 1 saiu', { exact: true })).toBeAttached();
    await expect(log.getByText('Rota 11 saiu', { exact: true })).toBeInViewport();

    const other = await context.newPage();
    await other.goto(geral);
    await send(other, 'Chegou agora');
    await expect(log.getByText('Chegou agora')).toBeAttached();
    await expect(log.getByText('Rota 11 saiu', { exact: true })).toBeInViewport();
    await send(page, 'Minha resposta');
    await expect(log.getByText('Minha resposta')).toBeInViewport();
    await page.reload();
    await expect(log.getByText('Minha resposta')).toBeAttached();

    await page.goto(geral);
    await page.getByRole('button', { name: /Buscar em/ }).click();
    await page.getByPlaceholder('Buscar mensagens, arquivos, canais e pessoas').fill('Rota 2 saiu');
    await page
        .getByRole('dialog')
        .getByRole('option', { name: /Rota 2 saiu/ })
        .click();
    await expect(log.getByText('Rota 2 saiu', { exact: true })).toBeInViewport();
});
