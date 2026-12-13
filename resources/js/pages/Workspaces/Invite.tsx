import { Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';

// shortcut: with no invites in the database, every code shows "Convite inválido" until Task 3
export default function Invite() {
    return (
        <AuthLayout title="Convite inválido" sub="Esse link expirou ou já foi usado. Peça um novo a quem te convidou.">
            <Button className="w-full" render={<Link href="/onboarding/workspace" />}>
                Criar um workspace
            </Button>
        </AuthLayout>
    );
}
