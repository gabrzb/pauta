import { router, usePage } from '@inertiajs/react';
import { LogOut } from 'lucide-react';
import { InviteCodeForm } from '@/components/invite-code-form';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';

interface Props {
    employee: boolean;
    [key: string]: unknown;
}

const logOut = (then?: string) => router.post('/logout', {}, { onSuccess: () => then && router.visit(then) });

/** Where a logged-in person without a workspace lands. */
export default function None() {
    const { employee } = usePage<Props>().props;

    if (employee)
        return (
            <AuthLayout
                aside={false}
                title="Seu acesso não está ativo"
                sub="Você não está em nenhum workspace agora. Isso acontece quando o acesso é bloqueado ou encerrado."
            >
                <p className="text-muted-foreground">
                    Fale com quem administra sua equipe. Se receber um novo código de acesso por e-mail, use-o para
                    entrar de novo.
                </p>
                <Button className="h-10 w-full" onClick={() => logOut('/login/code')}>
                    Entrar com um código de acesso
                </Button>
                <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                    <LogOut />
                    Sair
                </Button>
            </AuthLayout>
        );

    return (
        <AuthLayout
            aside={false}
            title="Você ainda não está em nenhum workspace"
            sub="Entre com o código do convite que você recebeu."
        >
            <InviteCodeForm />
            <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                <LogOut />
                Sair
            </Button>
        </AuthLayout>
    );
}
