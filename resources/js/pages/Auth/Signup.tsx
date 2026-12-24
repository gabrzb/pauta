import { useState, type FormEvent } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';
import { Field } from '@/components/field';
import { emailOk } from '@/lib/utils';

interface SignupProps {
    invite: { code: string; workspace: string; inviter: string; email: string } | null;
    [key: string]: unknown;
}

export default function Signup() {
    const { invite } = usePage<SignupProps>().props;
    const form = useForm({ name: '', email: invite?.email ?? '', password: '', invite: invite?.code ?? '' });
    const f = form.data;
    const [local, setErr] = useState<Record<string, string>>({});
    const err = {
        name: local.name ?? form.errors.name,
        email: local.email ?? form.errors.email,
        password: local.password ?? form.errors.password,
    };
    const strength = [
        f.password.length >= 8,
        /\d/.test(f.password),
        /[A-Z]/.test(f.password),
        /[^\w]/.test(f.password),
    ].filter(Boolean).length;
    const submit = (e: FormEvent) => {
        e.preventDefault();
        const errors: Record<string, string> = {};
        if (f.name.trim().split(' ').length < 2) errors.name = 'Informe nome e sobrenome.';
        if (!emailOk(f.email)) errors.email = 'Digite um e-mail válido.';
        if (f.password.length < 8) errors.password = 'Use pelo menos 8 caracteres.';
        setErr(errors);
        if (!Object.keys(errors).length) form.post('/signup');
    };
    return (
        <AuthLayout
            title={invite ? `Criar conta para entrar em ${invite.workspace}` : 'Criar sua conta'}
            sub={
                invite
                    ? `${invite.inviter} te convidou. Depois de confirmar o e-mail, você já entra no workspace.`
                    : 'Leva um minuto. Depois você cria um workspace ou entra no da sua equipe.'
            }
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                <Field
                    id="name"
                    label="Nome completo"
                    autoComplete="name"
                    autoFocus
                    value={f.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={err.name}
                />
                <Field
                    id="email"
                    label="E-mail de trabalho"
                    type="email"
                    autoComplete="email"
                    value={f.email}
                    onChange={(e) => form.setData('email', e.target.value)}
                    error={err.email}
                />
                <Field
                    id="password"
                    label="Senha"
                    type="password"
                    autoComplete="new-password"
                    value={f.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                    error={err.password}
                />
                {f.password && (
                    <div aria-live="polite" className="space-y-1">
                        <div className="flex gap-1">
                            {[0, 1, 2, 3].map((i) => (
                                <span
                                    key={i}
                                    className={cn(
                                        'h-1 flex-1 rounded',
                                        i < strength
                                            ? strength > 2
                                                ? 'bg-success'
                                                : 'bg-muted-foreground'
                                            : 'bg-border',
                                    )}
                                />
                            ))}
                        </div>
                        <p className="text-xs text-muted-foreground">
                            Senha {['muito fraca', 'fraca', 'razoável', 'boa', 'forte'][strength]}. Misture números,
                            maiúsculas e símbolos.
                        </p>
                    </div>
                )}
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    Criar conta
                </Button>
                <p className="text-xs text-muted-foreground">
                    Ao continuar você aceita os Termos de uso e a Política de privacidade.
                </p>
            </form>
            <p className="text-muted-foreground">
                Já tem conta?{' '}
                <Link href="/login" className="font-semibold text-primary hover:underline">
                    Entrar
                </Link>
            </p>
        </AuthLayout>
    );
}
