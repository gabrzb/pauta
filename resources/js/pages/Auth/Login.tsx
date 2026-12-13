import { useState, type FormEvent } from 'react';
import { Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { AuthLayout, Field, emailOk } from '@/layouts/auth-layout';

export default function Login() {
    const [email, setEmail] = useState('');
    const [pw, setPw] = useState('');
    const [err, setErr] = useState<{ email?: string; pw?: string }>({});
    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!emailOk(email)) return setErr({ email: 'Digite um e-mail válido, como nome@empresa.com.br.' });
        if (pw.length < 8) return setErr({ pw: 'A senha tem pelo menos 8 caracteres.' });
        setErr({});
        // shortcut: o envio para o servidor (e o Google) entram com o login da Tarefa 2
    };
    return (
        <AuthLayout
            title="Entrar no seu workspace"
            sub="Use o e-mail de trabalho. Enviamos um código de 6 dígitos se for seu primeiro acesso neste dispositivo."
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                <Field
                    id="email"
                    label="E-mail"
                    type="email"
                    autoComplete="email"
                    autoFocus
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    error={err.email}
                />
                <Field
                    id="senha"
                    label="Senha"
                    type="password"
                    autoComplete="current-password"
                    value={pw}
                    onChange={(e) => setPw(e.target.value)}
                    error={err.pw}
                    aux={
                        <Link href="/recuperar-senha" className="text-sm text-primary hover:underline">
                            Esqueci a senha
                        </Link>
                    }
                />
                <Button type="submit" className="h-10 w-full">
                    Entrar
                </Button>
                <div className="flex items-center gap-3 text-xs text-muted-foreground">
                    <span className="h-px flex-1 bg-border" />
                    ou
                    <span className="h-px flex-1 bg-border" />
                </div>
                <Button type="button" variant="outline" className="h-10 w-full">
                    Continuar com Google
                </Button>
            </form>
            <p className="text-muted-foreground">
                Novo por aqui?{' '}
                <Link href="/cadastro" className="font-semibold text-primary hover:underline">
                    Criar conta
                </Link>
            </p>
            <p className="border-t pt-4 text-muted-foreground">
                Recebeu um código da sua empresa?{' '}
                <Link href="/entrar/codigo" className="font-semibold text-primary hover:underline">
                    Entrar com código
                </Link>
            </p>
        </AuthLayout>
    );
}
