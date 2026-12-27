import { useState, type ReactNode } from 'react';
import { useForm } from '@inertiajs/react';
import { QRCodeSVG } from 'qrcode.react';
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
import { copy } from '@/lib/clipboard';
import { Field, FieldError } from '@/components/field';
import { t } from '@/lang';

export interface SecurityMethods {
    email: boolean;
    authenticator: boolean;
    key: boolean;
    password: boolean;
    recoveryCodes: number;
}

interface Change {
    title: string;
    description: ReactNode;
    action: string;
    method: 'post' | 'put' | 'delete';
    url: string;
    enabled?: boolean;
}

const LOCKOUT = t.security.emailOffRisk;

const CHANGES = {
    emailOn: {
        title: t.security.emailOnTitle,
        description: t.security.emailOnDesc,
        action: t.security.on,
        method: 'put',
        url: '/security/email',
        enabled: true,
    },
    emailOff: {
        title: t.security.emailOffTitle,
        description: LOCKOUT,
        action: t.security.off,
        method: 'put',
        url: '/security/email',
        enabled: false,
    },
    authenticatorOn: {
        title: t.security.appOnTitle,
        description: t.security.appOnDesc,
        action: t.common.continue,
        method: 'post',
        url: '/security/authenticator',
    },
    authenticatorOff: {
        title: t.security.appOffTitle,
        description: t.security.appOffDesc,
        action: t.security.off,
        method: 'delete',
        url: '/security/authenticator',
    },
    codesNew: {
        title: t.security.createCodes,
        description: t.security.createCodesDesc,
        action: t.security.createCodes,
        method: 'post',
        url: '/security/recovery-codes',
    },
    keyOn: {
        title: t.security.createKey,
        description: t.security.createKeyDesc,
        action: t.security.createKey,
        method: 'post',
        url: '/security/key',
    },
    keyNew: {
        title: t.security.createAnotherKey,
        description: t.security.createAnotherKeyDesc,
        action: t.security.createKey,
        method: 'post',
        url: '/security/key',
    },
    keyOff: {
        title: t.security.keyOffTitle,
        description: t.security.keyOffDesc,
        action: t.security.off,
        method: 'delete',
        url: '/security/key',
    },
} satisfies Record<string, Change>;

interface Enrollment {
    secret: string;
    uri: string;
}

export function Security({ security }: { security: SecurityMethods }) {
    const [change, setChange] = useState<Change>();
    const [enrollment, setEnrollment] = useState<Enrollment>();
    const [key, setKey] = useState('');
    const [codes, setCodes] = useState<string[]>();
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
            <Row title={title} desc={last ? t.security.lastOne(desc) : desc}>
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
            <h2 className="font-semibold">{t.security.heading}</h2>
            <p className="text-muted-foreground">{t.security.intro}</p>
            {!security.email && <p className="mt-2 font-medium">{LOCKOUT}</p>}
            <div className="mt-2">
                {row('email', t.common.email, t.security.emailDesc, CHANGES.emailOn, CHANGES.emailOff)}
                {row(
                    'authenticator',
                    t.security.app,
                    security.authenticator
                        ? `${t.security.appDesc} ${t.security.codesLeft(security.recoveryCodes)}`
                        : t.security.appDesc,
                    CHANGES.authenticatorOn,
                    CHANGES.authenticatorOff,
                    <Button
                        variant="outline"
                        size="sm"
                        aria-label={t.security.createCodes}
                        onClick={() => setChange(CHANGES.codesNew)}
                    >
                        {t.security.recoveryCodes}
                    </Button>,
                )}
                {row(
                    'key',
                    t.security.generatedKey,
                    t.security.generatedKeyDesc,
                    CHANGES.keyOn,
                    CHANGES.keyOff,
                    <Button variant="outline" size="sm" onClick={() => setChange(CHANGES.keyNew)}>
                        {t.security.createAnother}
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
                        if (flash.recoveryCodes) setCodes(flash.recoveryCodes as string[]);
                        if (typeof flash.key === 'string') setKey(flash.key);
                    }}
                />
            )}
            {enrollment && (
                <EnrollAuthenticator
                    {...enrollment}
                    onClose={() => setEnrollment(undefined)}
                    onDone={(flash) => {
                        setEnrollment(undefined);
                        setCodes(flash.recoveryCodes as string[]);
                    }}
                />
            )}
            {codes && <ShowCodes codes={codes} onClose={() => setCodes(undefined)} />}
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
                    label={t.security.currentPassword}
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

function EnrollAuthenticator({
    secret,
    uri,
    onClose,
    onDone,
}: Enrollment & { onClose: () => void; onDone: (flash: Record<string, unknown>) => void }) {
    const form = useForm({ code: '' });
    return (
        <FormDialog
            title={t.security.scanTitle}
            description={t.security.scanDesc}
            action={t.common.confirm}
            processing={form.processing}
            onClose={onClose}
            onSubmit={() =>
                form.put('/security/authenticator', {
                    preserveScroll: true,
                    onSuccess: (page) => onDone(page.flash),
                })
            }
        >
            {/* White in the dark theme too: cameras need the contrast. */}
            <QRCodeSVG value={uri} size={176} marginSize={2} title={t.security.qrCode} className="mx-auto rounded-md" />
            <Copyable id="secret" label={t.security.typeCode} value={secret} />
            <Field
                id="authenticator-code"
                label={t.common.sixDigitCode}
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
                    <DialogTitle>{t.common.keepKey}</DialogTitle>
                    <DialogDescription>{t.security.keepKeyDesc}</DialogDescription>
                </DialogHeader>
                <Copyable id="generated-key" label={t.common.key} value={value} />
                <DialogFooter>
                    <Button onClick={onClose}>{t.common.keyKept}</Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}

function ShowCodes({ codes, onClose }: { codes: string[]; onClose: () => void }) {
    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>{t.security.keepCodes}</DialogTitle>
                    <DialogDescription>{t.security.keepCodesDesc}</DialogDescription>
                </DialogHeader>
                <ul
                    aria-label={t.security.recoveryCodes}
                    className="grid grid-cols-2 gap-x-6 gap-y-2 rounded-md border p-4 font-mono"
                >
                    {codes.map((code) => (
                        <li key={code}>{code}</li>
                    ))}
                </ul>
                <DialogFooter>
                    <Button variant="outline" onClick={() => copy(codes.join('\n'), t.common.copied)}>
                        {t.security.copyCodes}
                    </Button>
                    <Button onClick={onClose}>{t.security.codesKept}</Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}

export function Copyable({ id, label, value }: { id: string; label: string; value: string }) {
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
            <Button type="button" variant="outline" className="h-9.5" onClick={() => copy(value, t.common.copied)}>
                {t.common.copy}
            </Button>
        </div>
    );
}
