import { NewPasswordForm } from '@/components/new-password-form';
import { AuthLayout } from '@/layouts/auth-layout';

export default function SetPassword({ email }: { email: string }) {
    return (
        <AuthLayout
            title="Crie sua senha"
            sub={
                <>
                    Nas próximas vezes, entre com <strong className="text-foreground">{email}</strong> e esta senha.
                </>
            }
        >
            <NewPasswordForm action="/login/code/password" email={email} label="Senha" submit="Salvar senha e entrar" />
        </AuthLayout>
    );
}
