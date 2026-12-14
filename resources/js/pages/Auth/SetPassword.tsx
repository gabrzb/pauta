import { useState } from 'react';
import { useForm } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout, Field } from '@/layouts/auth-layout';

/** After the first access code: the person chooses the password they log in with from then on. */
export default function SetPassword({ email }: { email: string }) {
    const form = useForm({ password: '', password_confirmation: '' });
    const [err, setErr] = useState('');
    return (
        <AuthLayout
            title="Crie sua senha"
            sub={
                <>
                    Nas próximas vezes, entre com <strong className="text-foreground">{email}</strong> e esta senha.
                </>
            }
        >
            <form
                className="space-y-4"
                noValidate
                onSubmit={(e) => {
                    e.preventDefault();
                    if (form.data.password.length < 8) return setErr('Use pelo menos 8 caracteres.');
                    if (form.data.password !== form.data.password_confirmation)
                        return setErr('As senhas não conferem.');
                    setErr('');
                    form.post('/login/code/password');
                }}
            >
                {/* Lets the password manager save the password for this account. */}
                <input type="hidden" name="username" autoComplete="username" value={email} readOnly />
                <Field
                    id="n1"
                    label="Senha"
                    type="password"
                    autoComplete="new-password"
                    autoFocus
                    value={form.data.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                />
                <Field
                    id="n2"
                    label="Repita a senha"
                    type="password"
                    autoComplete="new-password"
                    value={form.data.password_confirmation}
                    onChange={(e) => form.setData('password_confirmation', e.target.value)}
                    error={err || form.errors.password}
                />
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    Salvar senha e entrar
                </Button>
            </form>
        </AuthLayout>
    );
}
