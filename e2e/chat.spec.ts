import { expect, test, type Page } from '@playwright/test';
import { createWorkspace, email, joinFromInvite, signUp } from './support';

const send = async (page: Page, text: string) => {
    await page.getByPlaceholder(/^Mensagem em/).fill(text);
    await page.getByPlaceholder(/^Mensagem em/).press('Enter');
};

const openLive = async (page: Page, path: string) => {
    const subscribed = page.waitForResponse(
        (r) => r.url().endsWith('/broadcasting/auth') && !!r.request().postData()?.includes('conversations'),
    );
    await page.goto(path);
    expect((await subscribed).ok()).toBe(true);
};

test('a message from one tab shows up in the other without a reload, and offline ones wait in the queue', async ({
    page,
    context,
}) => {
    await signUp(page, 'Ana Souza', email('ana'));
    await createWorkspace(page, 'Rede Norte');
    await expect(page).toHaveURL(/\/w\/rede-norte\/c\/\d+$/);
    const general = new URL(page.url()).pathname;
    const other = await context.newPage();
    await openLive(other, general);
    await openLive(page, general);

    await send(page, 'Bom dia, pessoal');
    await expect(other.getByRole('log').getByText('Bom dia, pessoal')).toBeVisible();
    await expect(page.getByRole('log').getByText('Bom dia, pessoal')).toHaveCount(1);

    await page.getByPlaceholder(/^Mensagem em/).fill('Uma vez só');
    await page.getByPlaceholder(/^Mensagem em/).press('Control+Enter');
    await expect(other.getByRole('log').getByText('Uma vez só')).toBeVisible();
    await expect(other.getByRole('log').getByText('Uma vez só')).toHaveCount(1);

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

test('a long thread opens at its newest replies and brings the earlier ones on request', async ({ page }) => {
    test.setTimeout(90_000);
    await signUp(page, 'Davi Prado', email('davi'));
    await createWorkspace(page, 'Rede Oeste');
    await expect(page).toHaveURL(/\/w\/rede-oeste\/c\/\d+$/);
    await send(page, 'Quem sai hoje?');
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);
    await page.getByRole('log').getByRole('article').focus();
    await page.keyboard.press('r');
    const composer = page.getByPlaceholder('Responder…');
    for (let i = 1; i <= 52; i++) {
        await composer.fill(`Resposta ${i} aqui`);
        await composer.press('Enter');
    }
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);

    await page.reload();
    await expect(page.getByText('Resposta 52 aqui', { exact: true })).toBeVisible();
    await expect(page.getByText('Resposta 2 aqui', { exact: true })).toHaveCount(0);
    await expect(page.getByRole('log').getByRole('button', { name: /52 respostas/ })).toBeVisible();
    await page.getByRole('button', { name: 'Respostas anteriores' }).click();
    await expect(page.getByText('Resposta 1 aqui', { exact: true })).toBeAttached();
    await expect(page.getByText('Resposta 52 aqui', { exact: true })).toHaveCount(1);

    const root = (await page.getByRole('log').getByRole('article').first().getAttribute('id'))!.slice(2);
    const old = `${new URL(page.url()).pathname}?desde=${root}#m-${root}`;
    await page.goto(old);
    await expect(page).toHaveURL(new RegExp(`\\?from=${root}#m-${root}$`));
    await send(page, new URL(old, page.url()).href);
    const card = page.getByRole('log').getByRole('link', { name: /Quem sai hoje/ });
    await expect(card).toHaveAttribute('href', new RegExp(`\\?from=${root}#m-${root}$`));
});

test('going back in time keeps the place, still gets new messages, and the search opens at the message', async ({
    page,
    context,
}) => {
    test.setTimeout(90_000);
    await signUp(page, 'Bia Rocha', email('bia'));
    await createWorkspace(page, 'Rede Sul');
    await expect(page).toHaveURL(/\/w\/rede-sul\/c\/\d+$/);
    const general = new URL(page.url()).pathname;
    const log = page.getByRole('log');
    const composer = page.getByPlaceholder(/^Mensagem em/);

    await composer.pressSequentially('Rota 1 saiu');
    await composer.press('Enter');
    await expect(log.getByText('Rota 1 saiu', { exact: true })).toBeVisible();
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);
    await log.getByRole('article').hover();
    await log.getByRole('button', { name: 'Mais ações' }).click();
    await page.getByRole('menuitem', { name: 'Fixar no canal' }).click();
    await page.waitForTimeout(1200);
    await page.reload();
    await expect(composer).toHaveValue('');

    for (let i = 2; i <= 60; i++) await send(page, `Rota ${i} saiu`);
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);

    await openLive(page, general);
    await expect(log.getByRole('article')).toHaveCount(50);
    await expect(page.getByRole('button', { name: /1 fixada/ })).toContainText('Rota 1 saiu');
    await log.evaluate((el) => el.scrollTo(0, 0));
    await page.getByRole('button', { name: 'Mensagens anteriores' }).click();
    await expect(log.getByText('Rota 1 saiu', { exact: true })).toBeAttached();
    await expect(log.getByText('Rota 11 saiu', { exact: true })).toBeInViewport();

    const other = await context.newPage();
    await other.goto(general);
    await send(other, 'Chegou agora');
    await expect(log.getByText('Chegou agora')).toBeAttached();
    await expect(log.getByText('Rota 11 saiu', { exact: true })).toBeInViewport();
    await send(page, 'Minha resposta');
    await expect(log.getByText('Minha resposta')).toBeInViewport();
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);
    await page.reload();
    await expect(log.getByText('Minha resposta')).toBeAttached();

    await page.goto(general);
    await page.getByRole('button', { name: /Buscar em/ }).click();
    await page.getByPlaceholder('Buscar mensagens, arquivos, canais e pessoas').fill('Rota 2 saiu');
    await page
        .getByRole('dialog')
        .getByRole('option', { name: /Rota 2 saiu/ })
        .click();
    await expect(log.getByText('Rota 2 saiu', { exact: true })).toBeInViewport();
});

test('people are added to a private channel, find where the unread start, and write as a group', async ({
    page,
    browser,
}) => {
    test.setTimeout(90_000);
    const [bruno, clara] = [email('bruno'), email('clara')];
    await signUp(page, 'Alice Prado', email('alice'));
    await createWorkspace(page, 'Rede Leste', `${bruno}, ${clara}`);
    await expect(page).toHaveURL(/\/w\/rede-leste\/c\/\d+$/);
    const b = await joinFromInvite(browser, 'Bruno Reis', bruno);
    await joinFromInvite(browser, 'Clara Dias', clara);

    await page.getByRole('button', { name: 'Criar canal' }).click();
    await page.getByLabel('Nome', { exact: true }).fill('diretoria');
    await page.getByRole('switch').click();
    await page.getByRole('button', { name: 'Criar', exact: true }).click();
    await expect(page.getByPlaceholder('Mensagem em #diretoria')).toBeVisible();
    const board = new URL(page.url()).pathname;

    await page
        .getByRole('button', { name: /^Detalhes/ })
        .first()
        .click();
    await page.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await page.getByRole('dialog').getByText('Bruno Reis').click();
    await page.getByRole('dialog').getByRole('button', { name: 'Adicionar' }).click();
    await expect(page.getByText('Membros · 2')).toBeVisible();

    await b.getByRole('link', { name: 'diretoria' }).click();
    await expect(b.getByPlaceholder('Mensagem em #diretoria')).toBeVisible();
    await expect(b.getByText('Novas mensagens')).toHaveCount(0);
    await b.getByRole('link', { name: 'geral' }).click();
    await expect(b.getByPlaceholder('Mensagem em #geral')).toBeVisible();

    for (let i = 1; i <= 45; i++) await send(page, `Pauta ${i}`);
    const composer = page.getByPlaceholder('Mensagem em #diretoria');
    await composer.pressSequentially('@can');
    await expect(page.getByRole('option', { name: /@canal/ })).toBeVisible();
    await composer.press('Enter');
    await expect(composer).toHaveValue('@canal ');
    await composer.press('Enter');
    await expect(page.locator('[id^="m-local:"]')).toHaveCount(0);

    await b.goto(board);
    await expect(b.getByRole('separator').getByText('Novas mensagens')).toBeInViewport();
    await expect(b.getByRole('log').getByText('Pauta 1', { exact: true })).toBeInViewport();
    await b.getByRole('button', { name: 'Ir para o fim' }).click();
    await expect(b.getByRole('log').getByText('Pauta 45', { exact: true })).toBeInViewport();
    await expect(b.getByRole('button', { name: 'Ir para o fim' })).toHaveCount(0);

    await b.goto('/w/rede-leste');
    await expect(b).toHaveURL(new RegExp(`${board}$`));

    await page.getByRole('button', { name: 'Nova mensagem', exact: true }).click();
    await page.getByRole('dialog').getByText('Bruno Reis').click();
    await page.getByRole('dialog').getByText('Clara Dias').click();
    await page.getByRole('button', { name: 'Abrir conversa em grupo' }).click();
    await expect(page.getByRole('heading', { name: /Bruno Reis, Clara Dias/ }).first()).toBeVisible();
});
