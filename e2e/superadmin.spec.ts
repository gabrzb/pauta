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
    const download = root.waitForEvent('download');
    await root.getByRole('link', { name: 'Exportar CSV' }).click();
    const file = await download;
    expect(file.suggestedFilename()).toBe('historico.csv');
    const sheet = await readFile((await file.path())!, 'utf8');
    expect(sheet).toContain('Suspendeu o workspace;Porto Norte');
    expect(sheet).not.toContain('Reativou');
});
