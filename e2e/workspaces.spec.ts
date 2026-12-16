import { expect, test } from '@playwright/test';
import { createWorkspace, email, lastMail, signUp } from './support';

test('an invitee accepts by e-mail and switches between two workspaces', async ({ page, browser }) => {
    const carla = email('carla');
    await signUp(page, 'Ana Souza', email('ana'));
    await createWorkspace(page, 'Coletivo Lume', carla);
    await expect(page).toHaveURL(/\/w\/coletivo-lume\/c\/\d+$/);

    const link = (await lastMail(carla, 'convidou você')).match(/https?:\/\/\S+\/invite\/[A-Z0-9-]+/)?.[0];
    expect(link, 'invite link in the e-mail').toBeTruthy();

    const invitee = await (await browser.newContext()).newPage();
    await invitee.goto(new URL(link!).pathname);
    await expect(invitee.getByRole('heading', { name: 'Ana Souza te convidou' })).toBeVisible();
    await invitee.getByRole('link', { name: 'Criar conta' }).click();
    await signUp(invitee, 'Carla Mendes', carla);
    await expect(invitee).toHaveURL(new URL(link!).pathname);
    await invitee.getByRole('button', { name: 'Aceitar e entrar' }).click();
    await expect(invitee).toHaveURL(/\/w\/coletivo-lume\/c\/\d+$/);

    await createWorkspace(invitee, 'Feira Viva');
    await expect(invitee).toHaveURL(/\/w\/feira-viva\/c\/\d+$/);

    const rail = invitee.getByRole('navigation', { name: 'Workspaces' });
    await rail.getByRole('button', { name: 'Coletivo Lume' }).click();
    await expect(invitee).toHaveURL(/\/w\/coletivo-lume\/c\/\d+$/);
    await expect(rail.getByRole('button', { name: 'Coletivo Lume' })).toHaveAttribute('aria-current', 'page');
    await expect(rail.getByRole('button', { name: 'Feira Viva' })).toBeVisible();
});
