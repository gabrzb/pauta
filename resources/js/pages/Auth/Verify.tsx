import { useRef, useState } from 'react';
import { Link, usePage } from '@inertiajs/react';
import { ArrowLeft, MailCheck } from 'lucide-react';
import { AuthLayout } from '@/layouts/auth-layout';

export default function Verify() {
    const email = new URL(usePage().url, 'http://localhost').searchParams.get('email') ?? '';
    const [code, setCode] = useState(['', '', '', '', '', '']);
    const refs = useRef<(HTMLInputElement | null)[]>([]);
    const set = (i: number, v: string) => {
        const digits = v.replace(/\D/g, '');
        const next = [...code];
        digits
            .split('')
            .slice(0, 6 - i)
            .forEach((d, k) => (next[i + k] = d));
        if (!digits) next[i] = '';
        setCode(next);
        refs.current[Math.min(i + Math.max(digits.length, 0), 5)]?.focus();
        // shortcut: a conferência do código e o reenvio entram na Tarefa 2
    };
    return (
        <AuthLayout
            title="Confira seu e-mail"
            sub={
                <>
                    Enviamos um código de 6 dígitos para <strong className="text-foreground">{email}</strong>. Ele vale
                    por 10 minutos.
                </>
            }
        >
            <MailCheck className="size-8 text-muted-foreground" aria-hidden />
            <fieldset className="space-y-2">
                <legend className="sr-only">Código de verificação</legend>
                <div className="flex gap-2">
                    {code.map((c, i) => (
                        <input
                            key={i}
                            ref={(el) => {
                                refs.current[i] = el;
                            }}
                            inputMode="numeric"
                            autoComplete={i === 0 ? 'one-time-code' : 'off'}
                            aria-label={`Dígito ${i + 1}`}
                            value={c}
                            autoFocus={i === 0}
                            onChange={(e) => set(i, e.target.value)}
                            onKeyDown={(e) => e.key === 'Backspace' && !c && refs.current[i - 1]?.focus()}
                            className="h-12 w-full rounded-md border bg-card text-center font-mono text-xl outline-none focus:border-ring focus:ring-2 focus:ring-ring/30"
                        />
                    ))}
                </div>
            </fieldset>
            <p className="text-muted-foreground">Não chegou? Veja o spam.</p>
            <Link href="/cadastro" className="flex items-center gap-1 text-muted-foreground hover:text-foreground">
                <ArrowLeft className="size-4" />
                Usar outro e-mail
            </Link>
        </AuthLayout>
    );
}
