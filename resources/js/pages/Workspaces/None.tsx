import { Link, router, usePage } from '@inertiajs/react';
import { LogOut } from 'lucide-react';
import { InviteCodeForm } from '@/components/invite-code-form';
import { Button, buttonVariants } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';

interface Props {
    employee: boolean;
    /** The workspaces this person is in that a superadmin suspended. */
    suspended: string[];
    [key: string]: unknown;
}

const logOut = (then?: string) => router.post('/logout', {}, { onSuccess: () => then && router.visit(then) });

/** Where a logged-in person without a workspace lands. */
export default function None() {
    const { employee, suspended } = usePage<Props>().props;

    if (suspended.length > 0)
        return (
            <AuthLayout
                aside={false}
                title="Workspace suspenso"
                sub={`O acesso a ${suspended.join(' e ')} está suspenso para todas as pessoas. As conversas e os arquivos continuam guardados.`}
            >
                <p className="text-muted-foreground">Fale com quem administra o workspace para saber mais.</p>
                <Link href="/join" className={cn(buttonVariants({ variant: 'outline' }), 'h-10 w-full')}>
                    Entrar em outro workspace
                </Link>
                <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                    <LogOut />
                    Sair
                </Button>
            </AuthLayout>
        );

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
