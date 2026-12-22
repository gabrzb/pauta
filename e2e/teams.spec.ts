import { expect, test } from '@playwright/test';
import { createWorkspace, email, lastMail, logIn, password, signUp } from './support';

test('a Só mensagens employee redeems the e-mailed code, sets a password and sees only the group channels', async ({
    page,
    browser,
}) => {
    test.setTimeout(60_000);
    await signUp(page, 'Carla Mendes', email('carla'));
    await createWorkspace(page, 'Transportes Sul');
    await expect(page).toHaveURL(/\/w\/transportes-sul\/c\/\d+$/);
    await expect(page.getByRole('link', { name: /geral/ }).first()).toBeVisible();

    await page.goto('/w/transportes-sul/admin/employees');
    await page.getByRole('button', { name: 'Adicionar funcionários' }).click();
    const roberto = email('roberto', 'gmail-e2e.com');
    await page.getByLabel('Nome completo').fill('Roberto Nunes');
    await page.getByLabel('Matrícula', { exact: true }).fill('20431');
    await page.getByLabel('E-mail da pessoa').fill(roberto);
    await page.getByRole('button', { name: 'Enviar 1 código por e-mail' }).click();
    const shown = (await lastMail(roberto, 'código de acesso')).match(/AT-[A-Z0-9]{5}/)?.[0];
    expect(shown).toBeTruthy();
    await expect(page.getByRole('row', { name: /Roberto Nunes/ })).toContainText('Código enviado agora');

    // The group, with its own #motoristas-curitiba, takes Roberto into its channels.
    await page.goto('/w/transportes-sul/admin/groups/new');
    await page.getByLabel('Nome do grupo').fill('Motoristas Curitiba');
    await page.getByRole('radio', { name: /Só mensagens/ }).check();
    await page.getByRole('checkbox', { name: /Todas as pessoas/ }).click();
    await page.getByRole('button', { name: 'Criar grupo' }).click();
    await expect(page).toHaveURL(/\/admin\/groups\/\d+$/);

    const phone = await browser.newPage();
    await phone.goto('/login/code');
    await phone.getByLabel('Caractere 1 de 5').fill(shown!);
    await expect(phone.getByText('Transportes Sul')).toBeVisible();
    await expect(phone.getByText('Grupo Motoristas Curitiba')).toBeVisible();
    await phone.getByRole('button', { name: 'Entrar' }).click();
    await expect(phone.getByRole('heading', { name: 'Crie sua senha' })).toBeVisible();
    await phone.getByLabel('Senha', { exact: true }).fill(password);
    await phone.getByLabel('Repita a senha').fill(password);
    await phone.getByRole('button', { name: 'Salvar senha e entrar' }).click();
    await expect(phone).toHaveURL(/\/w\/transportes-sul/);
    await expect(phone.getByRole('link', { name: /motoristas-curitiba/ }).first()).toBeVisible();
    await expect(phone.getByRole('link', { name: /geral/ })).toHaveCount(0);

    // From then on Roberto logs in like anyone else.
    await phone.getByRole('button', { name: 'Conta e configurações' }).click();
    await phone.getByRole('menuitem', { name: 'Sair' }).click();
    await expect(phone).toHaveURL(/\/login$/);
    await logIn(phone, roberto);
    await expect(phone).toHaveURL(/\/w\/transportes-sul/);

    // Blocking takes the phone out by itself: the app reloads when the access is revoked.
    await page.goto('/w/transportes-sul/admin/employees');
    await page.getByRole('button', { name: 'Ações para Roberto Nunes' }).click();
    await page.getByRole('menuitem', { name: 'Bloquear acesso' }).click();
    await page.getByRole('button', { name: 'Bloquear' }).click();
    await expect(page.getByRole('row', { name: /Roberto Nunes/ })).toContainText('Suspenso em');
    await expect(phone).toHaveURL(/\/login$/);
});
