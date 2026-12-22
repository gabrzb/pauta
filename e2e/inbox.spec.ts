import { expect, test } from '@playwright/test';
import { createWorkspace, email, inviteFor, joinFromInvite, signUp } from './support';

test('DMs and mentions of two workspaces come together', async ({ page, browser }) => {
    test.setTimeout(45_000);
    const carla = email('carla');
    await signUp(page, 'Rafael Souza', email('rafael'));
    await createWorkspace(page, 'Atlas Cargas', carla);
    const reader = await joinFromInvite(browser, 'Carla Mendes', carla);

    const renata = await (await browser.newContext()).newPage();
    await signUp(renata, 'Renata Castilho', email('renata'));
    await createWorkspace(renata, 'Cooperativa Litoral', carla);
    await reader.goto(await inviteFor(carla));
    await reader.getByRole('button', { name: 'Aceitar e entrar' }).click();
    await expect(reader).toHaveURL(/\/w\/cooperativa-litoral\/c\/\d+$/);
    await reader.goto('/w/atlas-cargas/threads');

    await renata.reload();
    const composer = renata.getByPlaceholder(/^Mensagem/);
    await composer.fill('@Carla Mendes os contratos voltaram assinados?');
    await composer.press('Escape');
    await renata.route('**/messages', async (route) => {
        await new Promise((r) => setTimeout(r, 1500));
        await route.continue();
    });
    await composer.press('Enter');
    await renata.getByRole('button', { name: 'Nova mensagem', exact: true }).click();
    const picked = renata.getByRole('dialog').getByText('Carla Mendes');
    await expect(picked).toBeVisible();
    await expect(renata.locator('[id^="m-local:"]')).toHaveCount(1);
    await expect(renata.locator('[id^="m-local:"]')).toHaveCount(0);
    await picked.click();
    await renata.getByRole('button', { name: 'Abrir conversa' }).click();
    const dm = renata.getByPlaceholder('Mensagem para Carla Mendes');
    await dm.fill('Preciso fechar o lote hoje');
    await dm.press('Enter');

    const rail = reader.getByRole('navigation', { name: 'Workspaces' });
    await rail.getByRole('link', { name: 'Mensagens diretas, 1 não lidas' }).click();
    const list = reader.getByRole('navigation', { name: 'Mensagens diretas' });
    await list
        .getByRole('region', { name: 'Cooperativa Litoral' })
        .getByRole('link', { name: /Renata Castilho/ })
        .click();
    await expect(reader).toHaveURL(/\/w\/cooperativa-litoral\/c\/\d+$/);
    await expect(rail.getByRole('link', { name: 'Mensagens diretas', exact: true })).toHaveAttribute(
        'aria-current',
        'page',
    );
    await reader.getByRole('searchbox', { name: 'Buscar pessoas e mensagens' }).fill('lote');
    await expect(list.getByRole('link', { name: /fechar o lote/ })).toBeVisible();
    await reader.getByRole('searchbox').fill('xyz');
    await expect(list.getByText('Nada encontrado para “xyz”.')).toBeVisible();

    await reader.getByRole('button', { name: 'Menções, 1 novas' }).click();
    await reader
        .getByRole('dialog')
        .getByRole('link', { name: /contratos voltaram/ })
        .click();
    await expect(reader.getByRole('log').getByText('os contratos voltaram assinados?')).toBeVisible();
    await expect(reader.getByRole('button', { name: 'Menções', exact: true })).toBeVisible();

    await reader.getByRole('link', { name: 'Atividade' }).click();
    await expect(reader.getByRole('link', { name: /contratos voltaram/ })).toBeVisible();
});
