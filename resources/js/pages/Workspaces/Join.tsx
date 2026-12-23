import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { InviteCodeForm } from '@/components/invite-code-form';
import { AuthLayout } from '@/layouts/auth-layout';

export default function Join() {
    return (
        <AuthLayout
            title="Entrar em outro workspace"
            sub="Use o código do convite que você recebeu. Quem administra o workspace pode enviar um."
        >
            <InviteCodeForm />
            <Link
                href="/home"
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
            >
                <ArrowLeft className="size-4" />
                Voltar
            </Link>
        </AuthLayout>
    );
}
