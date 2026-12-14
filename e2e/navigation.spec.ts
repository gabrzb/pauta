import { expect, test } from '@playwright/test';
import { createWorkspace, email, signUp } from './support';

const pdf = Buffer.from('%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n');

test('the search finds a message, a file and a person', async ({ page }) => {
    await signUp(page, 'Helena Prado', email('helena'));
    await createWorkspace(page, 'Rotas Norte');
    await expect(page).toHaveURL(/\/w\/rotas-norte\/c\/\d+$/);

    await page.getByRole('textbox', { name: /Mensagem em/ }).fill('As entregas de amanhã saem cedo');
    await page.getByRole('button', { name: 'Enviar' }).click();
    await page
        .locator('input[type=file]')
        .setInputFiles({ name: 'escala-semana.pdf', mimeType: 'application/pdf', buffer: pdf });
    await expect(page.getByLabel('Remover escala-semana.pdf')).toBeVisible();
    await expect(page.getByText(/enviando/)).toBeHidden();
    await page.getByRole('button', { name: 'Enviar' }).click();
    await expect(page.getByRole('log').getByRole('link', { name: 'Baixar escala-semana.pdf' })).toBeVisible();

    await page.keyboard.press('Control+k');
    const box = page.getByPlaceholder('Buscar mensagens, arquivos, canais e pessoas');
    await box.fill('entrega');
    const results = page.getByRole('dialog');
    await expect(results.getByRole('option', { name: /entregas de amanhã/ })).toBeVisible();

    await box.fill('escala');
    await expect(results.getByRole('option', { name: /escala-semana\.pdf/ })).toBeVisible();

    await box.fill('Helena');
    await expect(
        results.getByRole('group', { name: 'Pessoas' }).getByRole('option', { name: 'Helena Prado' }),
    ).toBeVisible();

    await box.fill('palavra-que-nao-existe');
    await expect(results.getByText(/Nada encontrado/)).toBeVisible();
});
