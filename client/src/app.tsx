import { useEffect, useState, type FormEvent } from 'react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Field } from '@/layouts/auth-layout';
import { Server, type Status } from './mygo';

/** The app's only own screen: from here on, the window shows the server's site. */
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
            setError(err instanceof Error ? err.message : 'Algo deu errado. Tente de novo.');
        } finally {
            setBusy(false);
        }
    };

    if (!status) return null;
    return (
        <main className="flex min-h-dvh items-center justify-center p-6">
            <div className="w-full max-w-sm space-y-5">
                <div className="space-y-2">
                    <h1 className="text-2xl font-bold">
                        {status.failed ? 'Sem contato com o servidor' : 'Conecte ao servidor da sua empresa'}
                    </h1>
                    <p className="leading-relaxed text-muted-foreground">
                        {status.failed
                            ? 'Confira sua conexão e tente de novo.'
                            : 'É o mesmo endereço que você abre no navegador para usar o Pauta.'}
                    </p>
                </div>
                <form className="space-y-4" noValidate onSubmit={submit}>
                    <Field
                        id="address"
                        label="Endereço do servidor"
                        placeholder="chat.empresa.com.br"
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
                        {status.failed ? 'Tentar de novo' : 'Conectar'}
                    </Button>
                </form>
            </div>
        </main>
    );
}
