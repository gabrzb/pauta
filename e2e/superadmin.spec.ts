import { readFile } from 'node:fs/promises';
import { expect, test } from '@playwright/test';
import { createWorkspace, email, inviteFor, signUp, superadminPage } from './support';

test('the superadmin suspends and reactivates a workspace, cancels an invite and exports the history', async ({
    page,
    browser,
}) => {
    await signUp(page, 'Nina Prates', email('nina'));
    await createWorkspace(page, 'Porto Norte');
    const inside = page.url();

    const root = await superadminPage(browser);
    await root.getByLabel('Buscar workspace, administrador ou convite').fill('porto');
    await expect(root).toHaveURL(/q=porto/);
    const row = root.getByRole('row').filter({ hasText: 'Porto Norte' });
    const act = async (item: string | RegExp) => {
        await row.getByRole('button', { name: 'Ações para Porto Norte' }).click();
        await root.getByRole('menuitem', { name: item }).click();
    };

    const late = email('tarde');
    await act('Convidar administrador');
    await root.getByLabel('E-mail do administrador').fill(late);
    await root.getByRole('button', { name: 'Enviar convite' }).click();
    await expect(row).toContainText(late);
    const invite = await inviteFor(late);
    await act(/^Cancelar convite de/);
    await expect(row).not.toContainText(late);
    await page.goto(invite);
    await expect(page.getByRole('button', { name: 'Aceitar e entrar' })).toBeHidden();

    await act('Suspender workspace');
    await root.getByRole('alertdialog').getByRole('button', { name: 'Suspender workspace' }).click();
    await expect(row).toContainText('Suspenso');
    await page.goto(inside);
    await expect(page.getByRole('heading', { name: 'Workspace suspenso' })).toBeVisible();

    await act('Reativar workspace');
    await expect(row).not.toContainText('Suspenso');
    await page.goto(inside);
    await expect(page).toHaveURL(inside);

    await root.getByRole('link', { name: 'Histórico' }).click();
    await root.getByLabel('Ação').selectOption('workspace.suspended');
    await expect(root.getByRole('row').filter({ hasText: 'Suspendeu o workspace' })).toContainText('Porto Norte');
    const exportLink = root.getByRole('link', { name: 'Exportar CSV' });
    await expect(exportLink).toHaveAttribute('href', /workspace\.suspended/);
    const download = root.waitForEvent('download');
    await exportLink.click();
    const file = await download;
    expect(file.suggestedFilename()).toBe('historico.csv');
    const sheet = await readFile((await file.path())!, 'utf8');
    expect(sheet).toContain('Suspendeu o workspace;Porto Norte');
    expect(sheet).not.toContain('Reativou');
});

test('the superadmin names the platform, closes the sign-up and sets the mail server', async ({ page, browser }) => {
    const root = await superadminPage(browser);
    await root.getByRole('link', { name: 'Geral' }).click();
    const save = async () => {
        const saved = root.waitForResponse((res) => res.request().method() === 'PUT');
        await root.getByRole('button', { name: 'Salvar alterações' }).click();
        await saved;
        await expect(root.getByRole('button', { name: 'Salvar alterações' })).toBeDisabled();
    };
    await root.getByLabel('Nome da plataforma').fill('Conversa');
    await root.getByRole('switch', { name: 'Só por convite' }).click();
    await root.getByLabel('Espaço por workspace (GB)').fill('5');
    await save();
    const logo = await root.screenshot({ clip: { x: 0, y: 0, width: 300, height: 60 } });
    await root.getByLabel('Arquivo do logo').setInputFiles({ name: 'logo.png', mimeType: 'image/png', buffer: logo });
    await expect(root.getByRole('img', { name: 'Conversa' }).first()).toBeVisible();

    await page.goto('/login');
    await expect(page).toHaveTitle('Entrar no seu workspace · Conversa');
    const shown = page.getByRole('img', { name: 'Conversa' });
    await expect.poll(() => shown.evaluate((img: HTMLImageElement) => img.naturalHeight)).toBe(60);
    await expect(page.getByRole('link', { name: 'Criar conta' })).toBeHidden();
    await expect(page.getByRole('link', { name: 'Entrar com código' })).toBeVisible();
    await page.goto('/signup');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('alert')).toContainText('só para quem tem convite');

    await root.getByRole('link', { name: 'E-mail' }).click();
    await root.getByLabel('Servidor').fill('127.0.0.1');
    await root.getByLabel('Porta').fill('1');
    await root.getByLabel('E-mail do remetente').fill('oi@conversa.app');
    await root.getByRole('button', { name: 'Testar e salvar' }).click();
    await expect(root.getByRole('alert')).toContainText('Não foi possível conectar');
    await root.getByLabel('Porta').fill('1025');
    await root.getByRole('button', { name: 'Testar e salvar' }).click();
    await expect(root.getByText('Os e-mails saem por 127.0.0.1.')).toBeVisible();

    await root.getByRole('button', { name: 'Voltar ao servidor da instalação' }).click();
    await expect(root.getByText('servidor configurado na instalação')).toBeVisible();
    await root.getByRole('link', { name: 'Geral' }).click();
    await root.getByRole('button', { name: 'Remover logo' }).click();
    await expect(root.getByRole('button', { name: 'Remover logo' })).toBeHidden();
    await root.getByLabel('Nome da plataforma').fill('Pauta');
    await root.getByRole('switch', { name: 'Só por convite' }).click();
    await root.getByLabel('Espaço por workspace (GB)').fill('');
    await save();
    await expect(root.getByRole('navigation').getByRole('img', { name: 'Pauta' })).toBeVisible();
    await page.goto('/login');
    await expect(page.getByRole('link', { name: 'Criar conta' })).toBeVisible();
});
