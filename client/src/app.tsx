import { useEffect, useState, type FormEvent } from 'react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Field } from '@/components/field';
import { Wordmark } from '@/components/wordmark';
import { t } from '@/lang';
import { Server, type Status } from './mygo';

// What site.go answers to Server.connect.
const ERRORS: Record<string, string> = {
    unreachable: t.connect.unreachable,
    not_pauta: t.connect.notPauta,
    invalid: t.connect.invalid,
    https: t.connect.https,
};

export function App() {
    const [status, setStatus] = useState<Status>();
    const [address, setAddress] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string>();

    useEffect(() => {
        void Server.status().then((s) => {
            setAddress(s.address);
            setStatus(s);
        });
    }, []);

    const submit = async (e: FormEvent) => {
        e.preventDefault();
        setBusy(true);
        setError(undefined);
        try {
            await Server.connect(address);
        } catch (err) {
            setError((err instanceof Error && ERRORS[err.message]) || t.connect.error);
            setBusy(false);
        }
    };

    if (!status) return null;
    return (
        <main className="flex min-h-dvh items-center justify-center p-6">
            <div className="w-full max-w-sm space-y-5">
                <Wordmark />
                <div className="space-y-2">
                    <h1 className="text-2xl font-bold">{status.failed ? t.connect.failed : t.connect.title}</h1>
                    <p className="leading-relaxed text-muted-foreground">
                        {status.failed ? t.connect.failedHelp : t.connect.help}
                    </p>
                </div>
                <form className="space-y-4" noValidate onSubmit={submit}>
                    <Field
                        id="address"
                        label={t.connect.address}
                        placeholder={t.connect.example}
                        inputMode="url"
                        autoCapitalize="none"
                        autoCorrect="off"
                        spellCheck={false}
                        autoFocus
                        value={address}
                        onChange={(e) => setAddress(e.target.value)}
                        error={error}
                    />
                    <Button type="submit" className="h-10 w-full" disabled={busy}>
                        {busy && <Loader2 className="animate-spin" />}
                        {status.failed ? t.connect.again : t.connect.connect}
                    </Button>
                </form>
            </div>
        </main>
    );
}
