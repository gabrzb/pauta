import { useState } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout, Field } from '@/layouts/auth-layout';

export default function ResetPassword({ token, email, valid }: { token: string; email: string; valid: boolean }) {
    const form = useForm({ token, email, password: '', password_confirmation: '' });
    const [err, setErr] = useState('');
    const done = usePage().flash.reset === true;
    if (!valid && !done)
        return (
            <AuthLayout title="Link expirado" sub="Este link expirou ou já foi usado. Peça um novo.">
                <Button className="w-full" render={<Link href="/recuperar-senha" />}>
                    Pedir outro link
                </Button>
            </AuthLayout>
        );
    if (done)
        return (
            <AuthLayout title="Senha alterada" sub="Você saiu de todos os outros dispositivos por segurança.">
                <Button className="w-full" render={<Link href="/entrar" />}>
                    Entrar
                </Button>
            </AuthLayout>
        );
    return (
        <AuthLayout title="Escolha uma nova senha" sub="Use pelo menos 8 caracteres e não repita a anterior.">
            <form
                className="space-y-4"
                noValidate
                onSubmit={(e) => {
                    e.preventDefault();
                    if (form.data.password.length < 8) return setErr('Use pelo menos 8 caracteres.');
                    if (form.data.password !== form.data.password_confirmation)
                        return setErr('As senhas não conferem.');
                    setErr('');
                    form.post('/redefinir-senha');
                }}
            >
                {/* Lets the password manager save the new password for this account. */}
                <input type="hidden" name="username" autoComplete="username" value={email} readOnly />
                <Field
                    id="n1"
                    label="Nova senha"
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
                    error={err || form.errors.password || form.errors.email || form.errors.token}
                />
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    Salvar senha
                </Button>
            </form>
        </AuthLayout>
    );
}
