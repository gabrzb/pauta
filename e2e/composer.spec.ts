import { expect, test, type Page } from '@playwright/test';
import { createWorkspace, email, joinFromInvite, signUp } from './support';

const channelBox = (page: Page) => page.getByPlaceholder(/^Mensagem em/);
const threadBox = (page: Page) => page.getByPlaceholder('Responder…');
const log = (page: Page) => page.getByRole('log');
const row = (page: Page, text: string) => log(page).getByRole('article').filter({ hasText: text });
const settled = (page: Page) => expect(page.locator('[id^="m-local:"]')).toHaveCount(0);

const send = async (page: Page, text: string) => {
    await channelBox(page).fill(text);
    await channelBox(page).press('Enter');
};

const openThread = async (page: Page, text: string) => {
    await row(page, text).focus();
    await page.keyboard.press('r');
    await expect(page.locator('aside').getByText(text)).toBeVisible();
};

const createChannel = async (page: Page, name: string) => {
    await page.getByRole('button', { name: 'Criar canal' }).click();
    await page.getByLabel('Nome', { exact: true }).fill(name);
    await page.getByRole('dialog').getByRole('button', { name: 'Criar', exact: true }).click();
    await expect(page.getByPlaceholder(`Mensagem em #${name}`)).toBeVisible();
};

test('each thread keeps its own text, and replying to the channel too keeps the channel draft', async ({ page }) => {
    await signUp(page, 'Iara Nunes', email('iara'));
    await createWorkspace(page, 'Trilho Norte');
    await send(page, 'Primeira carga');
    await send(page, 'Segunda carga');
    await settled(page);

    await openThread(page, 'Primeira carga');
    await threadBox(page).fill('Só para a primeira');
    await openThread(page, 'Segunda carga');
    await expect(threadBox(page)).toHaveValue('');

    const saved = page.waitForResponse((r) => r.url().endsWith('/drafts') && r.request().method() === 'POST');
    await channelBox(page).fill('Ainda escrevendo');
    await saved;
    await page.locator('aside').getByRole('checkbox').click();
    await threadBox(page).fill('Chegou inteira');
    await threadBox(page).press('Enter');
    await expect(log(page).getByText('Chegou inteira')).toBeVisible();
    await settled(page);
    await page.reload();
    await expect(channelBox(page)).toHaveValue('Ainda escrevendo');
});

test('a refused message says why and stays until it is discarded, even after changing channels', async ({ page }) => {
    await signUp(page, 'Caio Brito', email('caio'));
    await createWorkspace(page, 'Trilho Sul');
    await createChannel(page, 'avisos');
    await page.getByRole('link', { name: 'geral' }).click();
    await expect(page.getByPlaceholder('Mensagem em #geral')).toBeVisible();

    await send(page, 'Texto curto');
    await settled(page);
    await row(page, 'Texto curto').focus();
    await page.keyboard.press('e');
    const editor = page.getByPlaceholder('Editar mensagem');
    await editor.fill('b'.repeat(4001));
    await editor.press('Control+Enter');
    await expect(page.getByText(/4000/)).toBeVisible();
    await expect(editor).toHaveValue('b'.repeat(4001));
    await editor.fill('Texto corrigido');
    await editor.press('Control+Enter');
    await expect(editor).toBeHidden();
    await expect(log(page).getByText('Texto corrigido')).toBeVisible();

    await page.route('**/messages', async (route) => {
        await new Promise((r) => setTimeout(r, 800));
        await route.continue();
    });
    await send(page, 'a'.repeat(4001));
    await page.getByRole('link', { name: 'avisos' }).click();
    await expect(page.getByPlaceholder('Mensagem em #avisos')).toBeVisible();
    await page.waitForTimeout(2500);
    await page.getByRole('link', { name: 'geral' }).click();
    await expect(log(page).getByRole('alert')).toContainText('Não enviada.');
    await row(page, 'aaaa').hover();
    await expect(row(page, 'aaaa').getByRole('button', { name: 'Mais ações' })).toHaveCount(0);
    await log(page).getByRole('button', { name: 'Descartar' }).click();
    await expect(row(page, 'aaaa')).toHaveCount(0);
});

test('a message refused by an archived channel stays on the page', async ({ page, context }) => {
    await signUp(page, 'Lia Porto', email('lia'));
    await createWorkspace(page, 'Trilho Leste');
    await createChannel(page, 'antigos');
    const path = new URL(page.url()).pathname;
    const other = await context.newPage();
    await other.goto(`${path}/settings`);
    await other.getByRole('button', { name: /^Arquivar/ }).click();
    await other
        .getByRole('alertdialog')
        .getByRole('button', { name: /^Arquivar/ })
        .click();
    await expect(other.getByRole('alertdialog')).toBeHidden();

    await send(page, 'Não pode sumir');
    await expect(row(page, 'Não pode sumir').getByRole('alert')).toBeVisible();
    await expect(page.getByText('Este canal está arquivado.')).toBeVisible();
    await page.waitForTimeout(500);
    await expect(row(page, 'Não pode sumir')).toBeVisible();
});

test('messages arrive in the order they were sent', async ({ page }) => {
    await signUp(page, 'Nilo Arruda', email('nilo'));
    await createWorkspace(page, 'Trilho Oeste');
    let first = true;
    await page.route('**/messages', async (route) => {
        if (first) {
            first = false;
            await new Promise((r) => setTimeout(r, 800));
        }
        await route.continue();
    });
    await send(page, 'Foto do canhoto');
    await send(page, 'Olhem isso');
    await settled(page);
    await page.reload();
    await expect(log(page).getByRole('article').nth(0)).toContainText('Foto do canhoto');
    await expect(log(page).getByRole('article').nth(1)).toContainText('Olhem isso');
});

test('shortcuts with Ctrl leave the message alone, and Escape closes one thing at a time', async ({ page }) => {
    await signUp(page, 'Sara Melo', email('sara'));
    await createWorkspace(page, 'Trilho Centro');
    await send(page, 'Saída às seis');
    await settled(page);

    await row(page, 'Saída às seis').focus();
    await page.keyboard.press('Control+s');
    await page.waitForTimeout(500);
    await row(page, 'Saída às seis').hover();
    await expect(row(page, 'Saída às seis').getByRole('button', { name: 'Salvar (S)' })).toBeVisible();

    await openThread(page, 'Saída às seis');
    await threadBox(page).pressSequentially('@Sa');
    await expect(page.getByRole('option', { name: 'Sara Melo' })).toBeVisible();
    await threadBox(page).press('Escape');
    await expect(page.getByRole('option', { name: 'Sara Melo' })).toBeHidden();
    await expect(threadBox(page)).toBeVisible();

    await row(page, 'Saída às seis').focus();
    await page.keyboard.press('e');
    await page.getByPlaceholder('Editar mensagem').press('Escape');
    await expect(page.getByPlaceholder('Editar mensagem')).toBeHidden();
    await expect(threadBox(page)).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(threadBox(page)).toBeHidden();
});

test('the mark of new messages stays in its own conversation', async ({ page, browser }) => {
    const bruno = email('bruno');
    await signUp(page, 'Alba Reis', email('alba'));
    await createWorkspace(page, 'Trilho Azul', bruno);
    const path = new URL(page.url()).pathname;
    const b = await joinFromInvite(browser, 'Bruno Dias', bruno);
    await page.goto('/w/trilho-azul/people');
    await send(b, 'Alguém na base?');
    await settled(b);

    await page.goto(path);
    await expect(page.getByRole('separator').getByText('Novas mensagens')).toBeVisible();
    await page.getByRole('button', { name: 'Nova mensagem', exact: true }).click();
    await page.getByRole('dialog').getByText('Bruno Dias').click();
    await page.getByRole('button', { name: 'Abrir conversa' }).click();
    const dm = page.getByPlaceholder('Mensagem para Bruno Dias');
    await dm.fill('Estou aqui');
    await dm.press('Enter');
    await expect(log(page).getByText('Estou aqui')).toBeVisible();
    await settled(page);
    await expect(page.getByRole('separator').getByText('Novas mensagens')).toHaveCount(0);
});
