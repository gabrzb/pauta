import { useState, type FormEvent } from 'react';
import { Link, useForm } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout, Field, emailOk } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';

export default function Signup() {
    const form = useForm({ name: '', email: '', password: '' });
    const f = { nome: form.data.name, email: form.data.email, senha: form.data.password };
    const [local, setErr] = useState<Record<string, string>>({});
    const err = {
        nome: local.nome ?? form.errors.name,
        email: local.email ?? form.errors.email,
        senha: local.senha ?? form.errors.password,
    };
    const strength = [f.senha.length >= 8, /\d/.test(f.senha), /[A-Z]/.test(f.senha), /[^\w]/.test(f.senha)].filter(
        Boolean,
    ).length;
    const submit = (e: FormEvent) => {
        e.preventDefault();
        const errors: Record<string, string> = {};
        if (f.nome.trim().split(' ').length < 2) errors.nome = 'Informe nome e sobrenome.';
        if (!emailOk(f.email)) errors.email = 'Digite um e-mail válido.';
        if (f.senha.length < 8) errors.senha = 'Use pelo menos 8 caracteres.';
        setErr(errors);
        if (!Object.keys(errors).length) form.post('/cadastro');
    };
    return (
        <AuthLayout
            title="Criar sua conta"
            sub="Leva um minuto. Depois você cria um workspace ou entra no da sua equipe."
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                <Field
                    id="nome"
                    label="Nome completo"
                    autoComplete="name"
                    autoFocus
                    value={f.nome}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={err.nome}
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
                    id="senha"
                    label="Senha"
                    type="password"
                    autoComplete="new-password"
                    value={f.senha}
                    onChange={(e) => form.setData('password', e.target.value)}
                    error={err.senha}
                />
                {f.senha && (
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
                <Link href="/entrar" className="font-semibold text-primary hover:underline">
                    Entrar
                </Link>
            </p>
        </AuthLayout>
    );
}
