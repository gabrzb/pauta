import { expect, test } from '@playwright/test';
import { createWorkspace, email, psql, signUp } from './support';

test('long lists come in pages, and the search looks at everyone', async ({ page }) => {
    await signUp(page, 'Carla Mendes', email('carla'));
    await createWorkspace(page, 'Porto Seco');
    const general = page.url();
    const ws = "(select id from workspaces where slug = 'porto-seco')";
    psql(
        `insert into users (name, email) select 'Pessoa ' || lpad(i::text, 2, '0'), 'pessoa' || i || '@porto-seco.test' from generate_series(1, 45) i`,
    );
    psql(
        `insert into workspace_members (workspace_id, user_id, role, employee_number) select ${ws}, id, 'messages_only', 10000 + id from users where email like '%@porto-seco.test'`,
    );
    psql(
        `insert into messages (conversation_id, user_id, body, pinned_at, created_at, updated_at) select ${general.match(/\d+$/)![0]}, (select created_by from conversations where workspace_id = ${ws} limit 1), 'Aviso ' || i, now() + i * interval '1 second', now(), now() from generate_series(1, 25) i`,
    );

    for (const path of ['admin', 'admin/employees']) {
        await page.goto(`/w/porto-seco/${path}`);
        await expect(page.getByRole('row', { name: /Pessoa 01/ })).toBeVisible();
        await expect(page.getByRole('row', { name: /Pessoa 40/ })).toHaveCount(0);
        await page.getByRole('link', { name: 'Próxima' }).click();
        await expect(page).toHaveURL(/page=2/);
        await expect(page.getByRole('row', { name: /Pessoa 01/ })).toHaveCount(0);

        await page.getByRole('textbox').fill('pessoa 40');
        await expect(page.getByRole('row', { name: /Pessoa 40/ })).toBeVisible();
        await expect(page.getByRole('row', { name: /Pessoa/ })).toHaveCount(1);
        await expect(page).toHaveURL(/q=pessoa(\+|%20)40$/);
    }

    await page.goto('/w/porto-seco/admin/groups');
    await page.getByRole('link', { name: 'Próxima' }).click();
    await expect(page.getByText('Pessoa 21')).toBeVisible();

    await page.goto(general);
    await page.getByPlaceholder('Mensagem em #geral').fill('pela metade');
    await page.getByRole('button', { name: 'Mensagens fixadas' }).click();
    const panel = page.getByRole('complementary').last();
    await expect(panel.getByText('Aviso 25')).toBeVisible();
    await panel.getByRole('link', { name: 'Próxima' }).click();
    await expect(panel.getByText('Aviso 5', { exact: true })).toBeVisible();
    await expect(panel.getByText('Aviso 25')).toHaveCount(0);
    await expect(page.getByPlaceholder('Mensagem em #geral')).toHaveValue('pela metade');
});
