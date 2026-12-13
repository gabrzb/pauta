import { useState } from 'react';
import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout, Field, emailOk } from '@/layouts/auth-layout';

export default function Forgot() {
    const [email, setEmail] = useState('');
    const [err, setErr] = useState('');
    return (
        <AuthLayout
            title="Recuperar senha"
            sub="Informe o e-mail da conta e enviamos um link para criar uma senha nova."
        >
            {/* shortcut: o envio do link e a troca de senha entram na Tarefa 2 */}
            <form
                className="space-y-4"
                noValidate
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!emailOk(email)) setErr('Digite um e-mail válido.');
                }}
            >
                <Field
                    id="email"
                    label="E-mail"
                    type="email"
                    autoFocus
                    autoComplete="email"
                    value={email}
                    onChange={(e) => (setEmail(e.target.value), setErr(''))}
                    error={err}
                />
                <Button type="submit" className="h-10 w-full">
                    Enviar link
                </Button>
            </form>
            <Link href="/entrar" className="flex items-center gap-1 text-muted-foreground hover:text-foreground">
                <ArrowLeft className="size-4" />
                Voltar para o login
            </Link>
        </AuthLayout>
    );
}
