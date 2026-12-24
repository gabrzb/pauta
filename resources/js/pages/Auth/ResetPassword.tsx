import { Link, usePage } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { NewPasswordForm } from '@/components/new-password-form';
import { AuthLayout } from '@/layouts/auth-layout';

export default function ResetPassword({ token, email, valid }: { token: string; email: string; valid: boolean }) {
    const done = usePage().flash.reset === true;
    if (!valid && !done)
        return (
            <AuthLayout title="Link expirado" sub="Este link expirou ou já foi usado. Peça um novo.">
                <Button className="w-full" render={<Link href="/forgot-password" />}>
                    Pedir outro link
                </Button>
            </AuthLayout>
        );
    if (done)
        return (
            <AuthLayout title="Senha alterada" sub="Você saiu de todos os outros dispositivos por segurança.">
                <Button className="w-full" render={<Link href="/login" />}>
                    Entrar
                </Button>
            </AuthLayout>
        );
    return (
        <AuthLayout title="Escolha uma nova senha" sub="Use pelo menos 8 caracteres e não repita a anterior.">
            <NewPasswordForm
                action="/reset-password"
                email={email}
                token={token}
                label="Nova senha"
                submit="Salvar senha"
            />
        </AuthLayout>
    );
}
