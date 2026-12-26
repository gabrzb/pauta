import { expect, test } from '@playwright/test';
import { createWorkspace, email, signUp, wentBack } from './support';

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

test('the shield in the sidebar takes an admin to the groups', async ({ page }) => {
    await signUp(page, 'Paula Reis', email('paula'));
    await createWorkspace(page, 'Base Oeste');
    await expect(page).toHaveURL(/\/w\/base-oeste\/c\/\d+$/);

    await page.getByRole('link', { name: 'Administração' }).click();
    await page.getByRole('navigation', { name: 'Administração' }).getByRole('link', { name: 'Grupos' }).click();
    await expect(page.getByRole('heading', { name: 'Grupos' })).toBeVisible();
});

test('any emoji can be searched and picked, as a reaction or in a message', async ({ page }) => {
    await signUp(page, 'Otávio Reis', email('otavio'));
    await createWorkspace(page, 'Docas Sul');

    const composer = page.getByRole('textbox', { name: /Mensagem em/ });
    await page.getByRole('button', { name: 'Emoji', exact: true }).click();
    await page.getByPlaceholder('Buscar emoji').fill('cafe');
    await expect(page.getByText('☕').first()).toBeVisible();
    await page.keyboard.press('Enter');
    await expect(composer).toHaveValue('☕');
    await composer.press('Enter');

    const row = page.getByRole('log').getByRole('article').last();
    await row.hover();
    await row.getByRole('button', { name: 'Reagir' }).click();
    await page.getByRole('navigation', { name: 'Categorias' }).getByRole('button', { name: 'Bandeiras' }).click();
    await page.getByRole('button', { name: 'bandeira: Brasil' }).click();
    await expect(row.getByRole('button', { name: '🇧🇷 1' })).toBeVisible();
});

test('on a phone, "Você" leads to the personal pages and logs out', async ({ page }) => {
    await signUp(page, 'Rita Campos', email('rita'));
    await createWorkspace(page, 'Doca Norte');
    await expect(page).toHaveURL(/\/w\/doca-norte\/c\/\d+$/);
    await page.setViewportSize({ width: 390, height: 844 });

    for (const [label, path] of [
        ['Threads', 'threads'],
        ['Rascunhos', 'drafts'],
        ['Itens salvos', 'saved'],
        ['Arquivos', 'files'],
        ['Preferências', 'preferences'],
    ]) {
        await page.getByRole('navigation', { name: 'Navegação principal' }).getByRole('link', { name: 'Você' }).click();
        await page.getByRole('navigation', { name: 'Você' }).getByRole('link', { name: label }).click();
        await expect(page).toHaveURL(new RegExp(`/${path}$`));
    }

    await page.goto('/w/doca-norte/admin/groups/new');
    await expect(page.getByRole('link', { name: 'Perfis de acesso' })).toBeInViewport({ ratio: 1 });
    await expect(page.getByLabel('Nome do grupo')).toBeInViewport({ ratio: 1 });

    await page.goto('/w/doca-norte/admin');
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);

    await page.goto('/w/doca-norte');
    await page.getByRole('link', { name: 'geral' }).click();
    await page.getByPlaceholder('Mensagem em #geral').fill('Chego às dez');
    await page.getByRole('button', { name: 'Enviar' }).click();
    const sent = page.getByRole('article').last();
    await sent.evaluate((el) => (el.dataset.same = 'yes'));
    await expect(sent).toHaveAttribute('id', /^m-\d+$/);
    await expect(sent).toHaveAttribute('data-same', 'yes');

    const list = page.getByRole('link', { name: 'Explorar canais' });
    await page.goBack();
    await expect(list).toBeVisible();
    await page.getByRole('link', { name: 'geral' }).click();
    await expect(list).toBeHidden();
    const cdp = await page.context().newCDPSession(page);
    const touch = (type: 'touchStart' | 'touchMove' | 'touchEnd', x?: number) =>
        cdp.send('Input.dispatchTouchEvent', { type, touchPoints: x ? [{ x, y: 400 }] : [] });
    await touch('touchStart', 60);
    for (let x = 80; x <= 300; x += 20) await touch('touchMove', x);
    await touch('touchEnd');
    await expect(page).toHaveURL(/\/w\/doca-norte$/);
    await expect(page.locator('#content')).toBeHidden();
    await page.getByRole('link', { name: 'geral' }).click();
    await expect(list).toBeHidden();

    const box = (await page.getByRole('article').last().boundingBox())!;
    const finger = [{ x: 200, y: box.y + box.height / 2 }];
    const actions = page.getByRole('dialog', { name: 'Ações da mensagem' });
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: finger });
    await expect(actions).toBeVisible();
    await page.waitForTimeout(300);
    await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await page.waitForTimeout(300);
    await expect(actions).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(actions).toBeHidden();

    await page.getByRole('article').last().click({ button: 'right' });
    await page.getByRole('dialog', { name: 'Ações da mensagem' }).getByRole('button', { name: 'Editar' }).click();
    await expect(page.getByPlaceholder('Editar mensagem')).toBeFocused();

    await wentBack(page);
    await page.goto('/w/doca-norte/profile');
    await page.getByRole('link', { name: 'Editar' }).click();
    await expect(page.getByLabel('Nome completo')).toBeVisible();
    await page.getByRole('link', { name: 'Voltar' }).click();
    await expect(page.getByLabel('Nome completo')).toBeHidden();
    await page.getByRole('navigation', { name: 'Você' }).getByRole('button', { name: 'Sair' }).click();
    await expect(page).toHaveURL(/\/login$/);
});

test('on a phone, going back closes the window on top and nothing else', async ({ page }) => {
    await signUp(page, 'Davi Rocha', email('davi'));
    await createWorkspace(page, 'Cais Sul');
    await expect(page).toHaveURL(/\/w\/cais-sul\/c\/\d+$/);
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/w/cais-sul/people');
    await page.goto('/w/cais-sul');
    const windows = page.locator('[role=dialog], [role=alertdialog], [role=menu]');

    await page.getByRole('button', { name: 'Criar canal' }).click();
    await expect(windows).toHaveCount(1);
    await page.goBack();
    await expect(windows).toHaveCount(0);
    await expect(page).toHaveURL(/\/w\/cais-sul$/);

    await page.getByRole('button', { name: 'Criar canal' }).click();
    await page.getByLabel('Nome', { exact: true }).fill('avisos');
    await page.getByRole('dialog').getByRole('button', { name: 'Criar', exact: true }).click();
    await expect(page.getByPlaceholder('Mensagem em #avisos')).toBeVisible();
    await page.goBack();
    await expect(page).toHaveURL(/\/w\/cais-sul$/);
    await expect(page.locator('#content')).toBeHidden();

    await page.getByRole('button', { name: 'Buscar' }).click();
    await page.getByRole('dialog').locator('input').first().fill('geral');
    await page.getByRole('listbox').getByRole('option', { name: /geral/ }).click();
    await expect(page.getByPlaceholder('Mensagem em #geral')).toBeVisible();
    await page.goBack();
    await expect(page).toHaveURL(/\/w\/cais-sul$/);
    await expect(page.locator('#content')).toBeHidden();

    await page.getByRole('link', { name: 'geral' }).click();
    await page.getByPlaceholder('Mensagem em #geral').fill('Carga liberada');
    await page.getByRole('button', { name: 'Enviar' }).click();
    const sent = page.getByRole('article').last();
    await expect(sent).toHaveAttribute('id', /^m-\d+$/);
    await sent.click({ button: 'right' });
    await page.getByRole('button', { name: 'Mais emojis' }).click();
    await expect(windows).toHaveCount(2);
    await page.goBack();
    await expect(windows).toHaveCount(1);
    await page.getByRole('button', { name: 'Excluir' }).click();
    await expect(page.getByRole('alertdialog')).toBeVisible();
    await expect(windows).toHaveCount(1);
    await page.goBack();
    await expect(windows).toHaveCount(0);
    await expect(sent).toBeVisible();
    await page.goBack();
    await expect(page).toHaveURL(/\/w\/cais-sul$/);
    await expect(page.locator('#content')).toBeHidden();
    await page.goBack();
    await expect(page).toHaveURL(/\/people$/);
});

test('the settings have their own side menu, which leads back to the workspace', async ({ page }) => {
    await signUp(page, 'Nara Lopes', email('nara'));
    await createWorkspace(page, 'Porto Leste');

    await page.getByRole('button', { name: 'Conta e configurações' }).click();
    await page.getByRole('menuitem', { name: 'Perfil' }).click();
    const menu = page.getByRole('navigation', { name: 'Configurações' });
    await expect(menu.getByRole('link', { name: 'Perfil' })).toHaveAttribute('aria-current', 'page');
    await menu.getByRole('link', { name: 'Preferências' }).click();
    await expect(page.getByRole('heading', { name: 'Preferências' })).toBeVisible();
    await menu.getByRole('link', { name: 'Voltar ao workspace' }).click();
    await expect(page).toHaveURL(/\/w\/porto-leste\/c\/\d+$/);
});
