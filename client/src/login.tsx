import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Field } from '@/layouts/auth-layout';
import { Screen, Submit, useAction } from './form';
import { Server, type Info } from './mygo';

export function Connect({ address, onDone }: { address: string; onDone: (info: Info) => void }) {
    const [value, setValue] = useState(address);
    const { busy, error, submit } = useAction();
    return (
        <Screen
            title="Conecte ao servidor da sua empresa"
            sub="É o mesmo endereço que você abre no navegador para usar o Pauta."
        >
            <form className="space-y-4" noValidate onSubmit={submit(async () => onDone(await Server.connect(value)))}>
                <Field
                    id="address"
                    label="Endereço do servidor"
                    placeholder="chat.empresa.com.br"
                    inputMode="url"
                    autoCapitalize="none"
                    autoCorrect="off"
                    spellCheck={false}
                    autoFocus
                    value={value}
                    onChange={(e) => setValue(e.target.value)}
                    error={error}
                />
                <Submit busy={busy}>Conectar</Submit>
            </form>
        </Screen>
    );
}

export function Password({
    name,
    onChange,
    onDone,
}: {
    name: string;
    onChange: () => void;
    onDone: (methods: string[]) => void;
}) {
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const { busy, error, submit } = useAction();
    return (
        <Screen title={`Entre no ${name}`}>
            <form
                className="space-y-4"
                noValidate
                onSubmit={submit(async () => onDone((await Server.login(email, password)).methods))}
            >
                <Field
                    id="email"
                    label="E-mail"
                    type="email"
                    autoComplete="username"
                    autoFocus
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                />
                <Field
                    id="password"
                    label="Senha"
                    type="password"
                    autoComplete="current-password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    error={error}
                />
                <Submit busy={busy}>Entrar</Submit>
            </form>
            <Button variant="ghost" className="h-10 w-full" onClick={onChange}>
                Trocar de servidor
            </Button>
        </Screen>
    );
}

const METHODS: Record<string, { label: string; sub: string; field: string }> = {
    email: {
        label: 'Usar o código por e-mail',
        sub: 'Enviamos um código para o seu e-mail.',
        field: 'Código de 6 dígitos',
    },
    authenticator: {
        label: 'Usar o aplicativo autenticador',
        sub: 'Digite o código que aparece no seu aplicativo autenticador.',
        field: 'Código de 6 dígitos',
    },
    key: { label: 'Usar a chave de acesso', sub: 'Digite a chave que você guardou.', field: 'Chave de acesso' },
};

export function Confirm({ methods, onBack, onDone }: { methods: string[]; onBack: () => void; onDone: () => void }) {
    const [method, setMethod] = useState(methods[0] ?? 'email');
    const [code, setCode] = useState('');
    const [sent, setSent] = useState(false);
    // Only the first method's code goes out with the password.
    const [emailed, setEmailed] = useState(methods[0] === 'email');
    const { busy, error, run, submit } = useAction();
    const resend = () =>
        run(async () => {
            await Server.resend();
            setSent(true);
        });
    const pick = (next: string) => {
        setMethod(next);
        setCode('');
        setSent(false);
        if (next === 'email' && !emailed) {
            setEmailed(true);
            void resend();
        }
    };
    const { sub, field } = METHODS[method] ?? METHODS.email;
    return (
        <Screen title="Confirme que é você" sub={sub}>
            <form
                className="space-y-4"
                noValidate
                onSubmit={submit(async () => {
                    await Server.confirm(method, code.trim());
                    onDone();
                })}
            >
                <Field
                    key={method}
                    id="code"
                    label={field}
                    inputMode={method === 'key' ? 'text' : 'numeric'}
                    autoComplete="one-time-code"
                    autoFocus
                    value={code}
                    onChange={(e) => setCode(e.target.value)}
                    error={error}
                />
                <Submit busy={busy}>Confirmar</Submit>
            </form>
            <div>
                {method === 'email' && (
                    <Button variant="ghost" className="h-10 w-full" disabled={busy} onClick={resend}>
                        {sent ? 'Código enviado. Enviar outro' : 'Enviar outro código'}
                    </Button>
                )}
                {methods
                    .filter((other) => other !== method)
                    .map((other) => (
                        <Button
                            key={other}
                            variant="ghost"
                            className="h-10 w-full"
                            disabled={busy}
                            onClick={() => pick(other)}
                        >
                            {METHODS[other]?.label}
                        </Button>
                    ))}
                <Button variant="ghost" className="h-10 w-full" onClick={onBack}>
                    Voltar
                </Button>
            </div>
        </Screen>
    );
}
