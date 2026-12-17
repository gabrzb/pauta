import { useState, type FormEvent } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { CircleAlert, Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { AuthLayout, Field, emailOk } from '@/layouts/auth-layout';

export default function Login({ google, signup }: { google: boolean; signup: boolean }) {
    const { flash } = usePage();
    const form = useForm({ email: '', password: '', remember: false });
    const [local, setLocal] = useState<{ email?: string; password?: string }>({});
    const err = { email: local.email ?? form.errors.email, password: local.password ?? form.errors.password };
    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!emailOk(form.data.email)) return setLocal({ email: 'Digite um e-mail válido, como nome@empresa.com.br.' });
        if (form.data.password.length < 8) return setLocal({ password: 'A senha tem pelo menos 8 caracteres.' });
        setLocal({});
        form.post('/login', { onFinish: () => form.reset('password') });
    };
    return (
        <AuthLayout
            title="Entrar no seu workspace"
            sub="Use o e-mail de trabalho. Enviamos um código de 6 dígitos se for seu primeiro acesso neste dispositivo."
        >
            {typeof flash.error === 'string' && (
                <p role="alert" className="flex items-center gap-1.5 text-destructive">
                    <CircleAlert className="size-4 shrink-0" />
                    {flash.error}
                </p>
            )}
            <form onSubmit={submit} className="space-y-4" noValidate>
                <Field
                    id="email"
                    label="E-mail"
                    type="email"
                    autoComplete="email"
                    autoFocus
                    value={form.data.email}
                    onChange={(e) => form.setData('email', e.target.value)}
                    error={err.email}
                />
                <Field
                    id="password"
                    label="Senha"
                    type="password"
                    autoComplete="current-password"
                    value={form.data.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                    error={err.password}
                    aux={
                        <Link href="/forgot-password" className="text-sm text-primary hover:underline">
                            Esqueci a senha
                        </Link>
                    }
                />
                <label className="flex items-center gap-2 text-sm">
                    <Checkbox
                        checked={form.data.remember}
                        onCheckedChange={(checked) => form.setData('remember', checked)}
                    />
                    Manter conectado neste dispositivo
                </label>
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    Entrar
                </Button>
                {google && (
                    <>
                        <div className="flex items-center gap-3 text-xs text-muted-foreground">
                            <span className="h-px flex-1 bg-border" />
                            ou
                            <span className="h-px flex-1 bg-border" />
                        </div>
                        {/* A plain <a>: Google needs a full page load. */}
                        <Button
                            variant="outline"
                            className="h-10 w-full"
                            nativeButton={false}
                            render={<a href={`/auth/google/redirect${form.data.remember ? '?remember=1' : ''}`} />}
                        >
                            Continuar com Google
                        </Button>
                    </>
                )}
            </form>
            {signup && (
                <p className="text-muted-foreground">
                    Novo por aqui?{' '}
                    <Link href="/signup" className="font-semibold text-primary hover:underline">
                        Criar conta
                    </Link>
                </p>
            )}
            <p className="border-t pt-4 text-muted-foreground">
                Recebeu um código da sua empresa?{' '}
                <Link href="/login/code" className="font-semibold text-primary hover:underline">
                    Entrar com código
                </Link>
            </p>
        </AuthLayout>
    );
}
