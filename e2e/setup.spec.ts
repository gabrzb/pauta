import { expect, test } from '@playwright/test';
import { codeFor, email, inviteFor, password, psql } from './support';

// The other flows share this database and their superadmin, who steps aside while a new install is set up.
test.beforeAll(() =>
    psql('update users set superadmin = false; update settings set set_up_at = null, mail_host = null'),
);
test.afterAll(() =>
    psql(
        "update users set superadmin = email like '%@pauta-e2e.com.br'; update settings set name = null, mail_host = null, mail_from = null",
    ),
);

test('a new install goes from the link to the first workspace, and the link then stops working', async ({ page }) => {
    const wrong = email('rita', 'errado-e2e.com.br');
    const right = email('rita', 'instala-e2e.com.br');
    const admin = email('ana');

    await page.goto('/setup?token=token-e2e');
    await expect(page).toHaveURL(/\/setup$/);
    await page.getByLabel('Nome completo').fill('Rita Lopes');
    await page.getByLabel('E-mail').fill(wrong);
    await page.getByLabel('Senha').fill(password);
    await page.getByRole('button', { name: 'Criar conta' }).click();

    await page.getByLabel('Servidor').fill('127.0.0.1');
    await page.getByLabel('Porta').fill('1');
    await page.getByLabel('E-mail do remetente').fill('oi@conversa.app');
    await page.getByRole('button', { name: 'Testar e salvar' }).click();
    await expect(page.getByRole('alert')).toContainText('Não foi possível conectar');
    await page.getByLabel('Porta').fill('1025');
    await page.getByRole('button', { name: 'Testar e salvar' }).click();

    await page.getByLabel('Seu e-mail').fill(right);
    await page.getByRole('button', { name: 'Enviar código' }).click();
    await page.getByLabel('Código de 6 dígitos').fill(await codeFor(right, 'código de verificação'));
    await page.getByRole('button', { name: 'Confirmar' }).click();

    await page.getByRole('button', { name: 'Gerar chave' }).click();
    await expect(page.getByLabel('Chave')).toHaveValue(/^\w{5}-\w{5}-\w{5}-\w{5}$/);
    await page.getByRole('button', { name: 'Já guardei a chave' }).click();

    await page.getByLabel('Nome da plataforma').fill('Conversa');
    await page.getByRole('button', { name: 'Continuar' }).click();
    await page.getByLabel('Nome do workspace').fill('Matriz');
    await page.getByLabel('E-mail do administrador').fill(right);
    await page.getByRole('button', { name: 'Criar e concluir' }).click();
    await expect(page.getByRole('alert')).toContainText('superadmin');
    await page.getByLabel('E-mail do administrador').fill(admin);
    await page.getByRole('button', { name: 'Criar e concluir' }).click();

    await expect(page).toHaveURL(/\/superadmin$/);
    await expect(page.getByRole('row').filter({ hasText: admin })).toContainText('Matriz');
    await inviteFor(admin);
    await page.goto('/setup?token=token-e2e');
    await expect(page.getByLabel('Nome completo')).toBeHidden();
    await expect(page.getByText('Página não encontrada')).toBeVisible();
});
