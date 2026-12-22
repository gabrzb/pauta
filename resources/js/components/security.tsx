import { useState, type ReactNode } from 'react';
import { useForm } from '@inertiajs/react';
import { QRCodeSVG } from 'qrcode.react';
import { toast } from 'sonner';
import { FormDialog } from '@/components/form-dialog';
import { Row } from '@/components/setting-row';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Switch } from '@/components/ui/switch';
import { Field, FieldError } from '@/layouts/auth-layout';

export interface SecurityMethods {
    email: boolean;
    authenticator: boolean;
    key: boolean;
    /** Whether the account has a password, asked again before a change. */
    password: boolean;
}

interface Change {
    title: string;
    description: ReactNode;
    action: string;
    method: 'post' | 'put' | 'delete';
    url: string;
    enabled?: boolean;
}

const LOCKOUT = 'Com o e-mail desligado, quem perde o celular e a chave não consegue mais entrar na conta.';

const CHANGES = {
    emailOn: {
        title: 'Ligar código por e-mail',
        description: 'Você vai poder receber no seu e-mail o código para entrar.',
        action: 'Ligar',
        method: 'put',
        url: '/security/email',
        enabled: true,
    },
    emailOff: {
        title: 'Desligar código por e-mail',
        description: LOCKOUT,
        action: 'Desligar',
        method: 'put',
        url: '/security/email',
        enabled: false,
    },
    authenticatorOn: {
        title: 'Ligar aplicativo autenticador',
        description: 'Tenha em mãos o celular com o aplicativo, como Google Authenticator ou Microsoft Authenticator.',
        action: 'Continuar',
        method: 'post',
        url: '/security/authenticator',
    },
    authenticatorOff: {
        title: 'Desligar aplicativo autenticador',
        description:
            'Os códigos do aplicativo param de funcionar. Para voltar a usar, será preciso ler um novo QR code.',
        action: 'Desligar',
        method: 'delete',
        url: '/security/authenticator',
    },
    keyOn: {
        title: 'Gerar chave',
        description: 'A chave serve para entrar quantas vezes você precisar. Ela aparece uma única vez.',
        action: 'Gerar chave',
        method: 'post',
        url: '/security/key',
    },
    keyNew: {
        title: 'Gerar outra chave',
        description: 'A chave atual para de funcionar. A nova aparece uma única vez.',
        action: 'Gerar chave',
        method: 'post',
        url: '/security/key',
    },
    keyOff: {
        title: 'Desligar chave gerada',
        description: 'A chave atual para de funcionar.',
        action: 'Desligar',
        method: 'delete',
        url: '/security/key',
    },
} satisfies Record<string, Change>;

interface Enrollment {
    secret: string;
    uri: string;
}

/** The second steps of the person's login: which are on, and turning each on or off. */
export function Security({ security }: { security: SecurityMethods }) {
    const [change, setChange] = useState<Change>();
    const [enrollment, setEnrollment] = useState<Enrollment>();
    const [key, setKey] = useState('');
    const count = [security.email, security.authenticator, security.key].filter(Boolean).length;

    const row = (
        method: 'email' | 'authenticator' | 'key',
        title: string,
        desc: string,
        on: Change,
        off: Change,
        extra?: ReactNode,
    ) => {
        const last = security[method] && count === 1;
        return (
            <Row title={title} desc={last ? `${desc} Para desligar, ligue outra forma antes.` : desc}>
                <div className="flex shrink-0 items-center gap-3">
                    {security[method] && extra}
                    <Switch
                        checked={security[method]}
                        disabled={last}
                        onCheckedChange={(checked) => setChange(checked ? on : off)}
                        aria-label={title}
                    />
                </div>
            </Row>
        );
    };

    return (
        <section>
            <h2 className="font-semibold">Confirmação ao entrar</h2>
            <p className="text-muted-foreground">
                Além da senha, pedimos uma destas formas: em toda entrada para quem administra, e só em dispositivo novo
                para os demais. Ligue quantas quiser e escolha qual usar na hora de entrar; pelo menos uma fica ligada.
            </p>
            {!security.email && <p className="mt-2 font-medium">{LOCKOUT}</p>}
            <div className="mt-2">
                {row(
                    'email',
                    'E-mail',
                    'Um código de 6 dígitos enviado para o seu e-mail.',
                    CHANGES.emailOn,
                    CHANGES.emailOff,
                )}
                {row(
                    'authenticator',
                    'Aplicativo autenticador',
                    'Um código de 6 dígitos que o aplicativo mostra no celular.',
                    CHANGES.authenticatorOn,
                    CHANGES.authenticatorOff,
                )}
                {row(
                    'key',
                    'Chave gerada',
                    'Uma chave que você guarda e digita ao entrar.',
                    CHANGES.keyOn,
                    CHANGES.keyOff,
                    <Button variant="outline" size="sm" onClick={() => setChange(CHANGES.keyNew)}>
                        Gerar outra
                    </Button>,
                )}
            </div>
            {change && (
                <ConfirmChange
                    change={change}
                    password={security.password}
                    onClose={() => setChange(undefined)}
                    onDone={(flash) => {
                        setChange(undefined);
                        if (flash.authenticator) setEnrollment(flash.authenticator as Enrollment);
                        if (typeof flash.key === 'string') setKey(flash.key);
                    }}
                />
            )}
            {enrollment && <EnrollAuthenticator {...enrollment} onClose={() => setEnrollment(undefined)} />}
            {key && <ShowKey value={key} onClose={() => setKey('')} />}
        </section>
    );
}

function ConfirmChange({
    change,
    password,
    onClose,
    onDone,
}: {
    change: Change;
    password: boolean;
    onClose: () => void;
    onDone: (flash: Record<string, unknown>) => void;
}) {
    const form = useForm({ current_password: '' });
    const [refused, setRefused] = useState<string>();
    return (
        <FormDialog
            title={change.title}
            description={change.description}
            action={change.action}
            processing={form.processing}
            onClose={onClose}
            onSubmit={() => {
                form.transform((data) => ({ ...data, enabled: change.enabled }));
                form.submit(change.method, change.url, {
                    preserveScroll: true,
                    onError: (errors) => setRefused((errors as Record<string, string>).method),
                    onSuccess: (page) => onDone(page.flash),
                });
            }}
        >
            {password && (
                <Field
                    id="current-password"
                    label="Sua senha atual"
                    type="password"
                    autoComplete="current-password"
                    autoFocus
                    value={form.data.current_password}
                    onChange={(e) => form.setData('current_password', e.target.value)}
                    error={form.errors.current_password}
                />
            )}
            <FieldError id="change-e" error={refused} />
        </FormDialog>
    );
}

function EnrollAuthenticator({ secret, uri, onClose }: Enrollment & { onClose: () => void }) {
    const form = useForm({ code: '' });
    return (
        <FormDialog
            title="Leia o QR code no aplicativo"
            description="No aplicativo autenticador, adicione uma conta e aponte a câmera para o código. Depois digite os 6 dígitos que ele mostrar."
            action="Confirmar"
            processing={form.processing}
            onClose={onClose}
            onSubmit={() => form.put('/security/authenticator', { preserveScroll: true, onSuccess: onClose })}
        >
            {/* White in the dark theme too: cameras need the contrast. */}
            <QRCodeSVG
                value={uri}
                size={176}
                marginSize={2}
                title="QR code do aplicativo autenticador"
                className="mx-auto rounded-md"
            />
            <Copyable id="secret" label="Ou digite este código no aplicativo" value={secret} />
            <Field
                id="authenticator-code"
                label="Código de 6 dígitos"
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                autoFocus
                value={form.data.code}
                onChange={(e) => form.setData('code', e.target.value.replace(/\D/g, ''))}
                error={form.errors.code}
            />
        </FormDialog>
    );
}

function ShowKey({ value, onClose }: { value: string; onClose: () => void }) {
    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Guarde sua chave</DialogTitle>
                    <DialogDescription>
                        Ela só aparece agora. Guarde num gerenciador de senhas ou anote num lugar seguro. Se perder,
                        gere outra.
                    </DialogDescription>
                </DialogHeader>
                <Copyable id="generated-key" label="Chave" value={value} />
                <DialogFooter>
                    <Button onClick={onClose}>Já guardei a chave</Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}

function Copyable({ id, label, value }: { id: string; label: string; value: string }) {
    return (
        <div className="flex items-end gap-2">
            <div className="flex-1">
                <Field
                    id={id}
                    label={label}
                    readOnly
                    className="h-9.5 font-mono"
                    value={value}
                    onFocus={(e) => e.target.select()}
                />
            </div>
            <Button
                type="button"
                variant="outline"
                className="h-9.5"
                onClick={() =>
                    void navigator.clipboard?.writeText(value).then(
                        () => toast('Copiado'),
                        () => toast.error('Não foi possível copiar'),
                    )
                }
            >
                Copiar
            </Button>
        </div>
    );
}
