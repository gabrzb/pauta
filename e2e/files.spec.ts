import { expect, test } from '@playwright/test';
import { createWorkspace, email, signUp } from './support';

const pdf = Buffer.from('%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n');

test('an attachment goes to the bucket, comes back on download, and one over 25 MB is refused', async ({ page }) => {
    await signUp(page, 'Marcos Oliveira', email('marcos'));
    await createWorkspace(page, 'Frota Leste');
    await expect(page).toHaveURL(/\/w\/frota-leste\/c\/\d+$/);
    const picker = page.locator('input[type=file]');

    await picker.setInputFiles({
        name: 'grande.pdf',
        mimeType: 'application/pdf',
        buffer: Buffer.alloc(26 * 1024 * 1024),
    });
    await expect(page.getByText('grande.pdf: o arquivo passa do limite de 25 MB.')).toBeVisible();

    await picker.setInputFiles({ name: 'escala.pdf', mimeType: 'application/pdf', buffer: pdf });
    await expect(page.getByLabel('Remover escala.pdf')).toBeVisible();
    await expect(page.getByText(/enviando/)).toBeHidden();
    await page.getByRole('button', { name: 'Enviar' }).click();

    const download = page.getByRole('log').getByRole('link', { name: 'Baixar escala.pdf' });
    await expect(download).toBeVisible();
    const res = await page.request.get((await download.getAttribute('href'))!);
    expect(res.ok()).toBe(true);
    expect(await res.body()).toEqual(pdf);

    await page.goto(page.url().replace(/\/c\/\d+$/, '/files'));
    await expect(page.getByRole('link', { name: 'Baixar escala.pdf' })).toBeVisible();
});
