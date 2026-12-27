import { expect, test } from '@playwright/test';
import { authenticatorCode, codeFor, createWorkspace, email, logIn, password, signUp, superadminPage } from './support';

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

test('an admin confirms a code on every login', async ({ page, browser }) => {
    const address = email('bruno');
    await signUp(page, 'Bruno Lima', address);
    await createWorkspace(page, 'Frota Sul');
    await expect(page).toHaveURL(/\/w\/frota-sul\//);

    const laptop = await (await browser.newContext()).newPage();
    await logIn(laptop, address);
    await expect(laptop).toHaveURL(/\/verify$/);
    await laptop.getByLabel('Dígito 1').fill(await codeFor(address, 'Seu código para entrar'));
    await expect(laptop).toHaveURL(/\/w\/frota-sul(\/|$)/);

    await laptop.getByRole('button', { name: 'Conta e configurações' }).click();
    await laptop.getByRole('menuitem', { name: 'Sair' }).click();
    await expect(laptop).toHaveURL(/\/login$/);
    await expect(laptop.getByRole('img', { name: 'Frota Sul' })).toBeVisible();

    await logIn(laptop, address);
    await expect(laptop).toHaveURL(/\/verify$/);
});

test('someone turns on the generated key and logs in with it', async ({ page }) => {
    const address = email('davi');
    await signUp(page, 'Davi Rocha', address);
    await createWorkspace(page, 'Carga Norte');

    await page.goto('/w/carga-norte/preferences');
    await page.getByRole('tab', { name: 'Segurança' }).click();
    await expect(page.getByRole('switch', { name: 'E-mail' })).toBeDisabled();
    await page.getByRole('switch', { name: 'Chave gerada' }).click();
    await page.getByLabel('Sua senha atual').fill(password);
    await page.getByRole('button', { name: 'Gerar chave' }).click();
    const key = await page.getByLabel('Chave', { exact: true }).inputValue();
    expect(key).not.toBe('');
    await page.getByRole('button', { name: 'Já guardei a chave' }).click();
    await expect(page.getByRole('switch', { name: 'E-mail' })).toBeEnabled();

    await page.getByRole('button', { name: 'Sair' }).click();
    await expect(page).toHaveURL(/\/login$/);
    await logIn(page, address);
    await expect(page).toHaveURL(/\/verify$/);
    await page.getByRole('button', { name: 'Usar a chave gerada' }).click();
    await page.getByLabel('Chave', { exact: true }).fill(key);
    await page.getByRole('button', { name: 'Entrar', exact: true }).click();
    await expect(page).toHaveURL(/\/w\/carga-norte(\/|$)/);
});

test('someone swaps the e-mail code for an authenticator app', async ({ page }) => {
    const address = email('elisa');
    await signUp(page, 'Elisa Prado', address);
    await createWorkspace(page, 'Rota Leste');

    await page.goto('/w/rota-leste/preferences');
    await page.getByRole('tab', { name: 'Segurança' }).click();
    await page.getByRole('switch', { name: 'Aplicativo autenticador' }).click();
    await page.getByLabel('Sua senha atual').fill(password);
    await page.getByRole('button', { name: 'Continuar' }).click();
    await expect(page.getByRole('img', { name: 'QR code do aplicativo autenticador' })).toBeVisible();
    const secret = await page.getByLabel('Ou digite este código no aplicativo').inputValue();
    await page.getByLabel('Código de 6 dígitos').fill(authenticatorCode(secret));
    await page.getByRole('button', { name: 'Confirmar' }).click();
    const codes = page.getByRole('list', { name: 'Códigos de recuperação' }).getByRole('listitem');
    await expect(codes).toHaveCount(8);
    const recovery = (await codes.first().textContent())!;
    await page.getByRole('button', { name: 'Já guardei os códigos' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    await expect(page.getByText('Restam 8 códigos de recuperação.')).toBeVisible();

    await page.getByRole('switch', { name: 'E-mail' }).click();
    await page.getByLabel('Sua senha atual').fill(password);
    await page.getByRole('button', { name: 'Desligar' }).click();
    await expect(page.getByRole('switch', { name: 'E-mail' })).not.toBeChecked();
    await expect(page.getByRole('switch', { name: 'Aplicativo autenticador' })).toBeDisabled();

    await page.getByRole('button', { name: 'Sair' }).click();
    await expect(page).toHaveURL(/\/login$/);
    await logIn(page, address);
    await expect(page).toHaveURL(/\/verify$/);
    await expect(page.getByRole('button', { name: 'Receber código por e-mail' })).toBeHidden();
    await page.getByLabel('Dígito 1').fill(authenticatorCode(secret, 1));
    await expect(page).toHaveURL(/\/w\/rota-leste(\/|$)/);

    await page.goto('/w/rota-leste/preferences');
    await page.getByRole('button', { name: 'Sair' }).click();
    await logIn(page, address);
    await page.getByRole('button', { name: 'Perdi o celular: usar um código de recuperação' }).click();
    await page.getByLabel('Código de recuperação').fill(recovery);
    await page.getByRole('button', { name: 'Entrar', exact: true }).click();
    await expect(page).toHaveURL(/\/w\/rota-leste(\/|$)/);
});
