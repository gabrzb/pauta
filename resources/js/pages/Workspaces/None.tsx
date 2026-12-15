import { useState } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { LogOut } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { AuthLayout } from '@/layouts/auth-layout';

interface Props {
    employee: boolean;
    [key: string]: unknown;
}

const logOut = (then?: string) => router.post('/logout', {}, { onSuccess: () => then && router.visit(then) });

/** Where a logged-in person without a workspace lands. */
export default function None() {
    const { employee } = usePage<Props>().props;
    const [code, setCode] = useState('');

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
            sub="Crie um para a sua equipe ou entre no de alguém com o código do convite."
        >
            <Button className="h-10 w-full" render={<Link href="/onboarding/workspace" />}>
                Criar workspace
            </Button>
            <form
                className="space-y-2 border-t pt-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    router.visit(`/invite/${encodeURIComponent(code.trim())}`);
                }}
            >
                <Label htmlFor="cod">Recebeu um convite?</Label>
                <div className="flex gap-2">
                    <Input
                        id="cod"
                        placeholder="Código, ex.: AT-7K2Q9"
                        value={code}
                        onChange={(e) => setCode(e.target.value.toUpperCase())}
                    />
                    <Button type="submit" variant="outline" disabled={code.trim().length < 5}>
                        Entrar
                    </Button>
                </div>
            </form>
            <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                <LogOut />
                Sair
            </Button>
        </AuthLayout>
    );
}
