import { useState } from 'react';
import { useForm } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Field } from '@/components/field';
import { Button } from '@/components/ui/button';

export function NewPasswordForm({
    action,
    email,
    token,
    label,
    submit,
}: {
    action: string;
    email: string;
    token?: string;
    label: string;
    submit: string;
}) {
    const form = useForm({ token, email, password: '', password_confirmation: '' });
    const [err, setErr] = useState('');
    const { errors } = form;
    return (
        <form
            className="space-y-4"
            noValidate
            onSubmit={(e) => {
                e.preventDefault();
                if (form.data.password.length < 8) return setErr('Use pelo menos 8 caracteres.');
                if (form.data.password !== form.data.password_confirmation) return setErr('As senhas não conferem.');
                setErr('');
                form.post(action);
            }}
        >
            {/* Lets the password manager save the new password for this account. */}
            <input type="hidden" name="username" autoComplete="username" value={email} readOnly />
            <Field
                id="n1"
                label={label}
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
                error={err || errors.password || errors.email || errors.token}
            />
            <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                {form.processing && <Loader2 className="animate-spin" />}
                {submit}
            </Button>
        </form>
    );
}
