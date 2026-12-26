import { useState, type ComponentProps, type FormEvent, type ReactNode } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { ArrowRight, AtSign, CircleAlert, Loader2, LockKeyhole, type LucideIcon } from 'lucide-react';
import { PautaStage } from '@/components/pauta-stage';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group';
import { AuthLayout } from '@/layouts/auth-layout';
import { inApp, isPauta, usePlatform } from '@/lib/platform';
import { cn } from '@/lib/utils';
import { FieldError } from '@/components/field';
import { emailOk } from '@/lib/utils';
import { LanguagePicker } from '@/components/language-picker';
import { t } from '@/lang';

const tall = 'h-12.5 lg:h-[min(50px,44*var(--u,1.14px))]';

function IconField({
    id,
    label,
    icon: Icon,
    error,
    aux,
    ...props
}: ComponentProps<'input'> & { id: string; label: string; icon: LucideIcon; error?: string; aux?: ReactNode }) {
    return (
        <div className="space-y-1.5">
            <InputGroup className={cn(tall, 'rounded-xl border-transparent bg-muted dark:bg-muted')}>
                <InputGroupInput
                    id={id}
                    aria-label={label}
                    placeholder={label}
                    aria-invalid={!!error}
                    aria-describedby={error ? `${id}-e` : undefined}
                    className="h-full text-base md:text-[15px]"
                    {...props}
                />
                <InputGroupAddon className="pl-4">
                    <Icon className="size-4.5" />
                </InputGroupAddon>
                {aux && (
                    <InputGroupAddon align="inline-end" className="pr-4">
                        {aux}
                    </InputGroupAddon>
                )}
            </InputGroup>
            <FieldError id={`${id}-e`} error={error} />
        </div>
    );
}

function GoogleLogo() {
    return (
        <svg viewBox="0 0 18 18" aria-hidden className="size-4.5">
            <path
                fill="#ea4335"
                d="M9 3.563c1.328 0 2.516.457 3.454 1.35l2.568-2.569C13.463.893 11.426 0 9 0 5.483 0 2.441 2.017.96 4.957l2.992 2.322C4.661 5.145 6.653 3.563 9 3.563z"
            />
            <path
                fill="#4285f4"
                d="M17.618 9.206c0-.588-.057-1.159-.143-1.706H9v3.382h4.852c-.217 1.111-.847 2.056-1.792 2.693l2.899 2.25c1.691-1.568 2.659-3.885 2.659-6.619z"
            />
            <path
                fill="#fbbc05"
                d="M3.949 10.721A5.5 5.5 0 0 1 3.664 9c0-.6.101-1.177.285-1.721L.956 4.957A8.96 8.96 0 0 0 0 9c0 1.455.345 2.828.96 4.042z"
            />
            <path
                fill="#34a853"
                d="M9 18c2.43 0 4.474-.799 5.959-2.179l-2.899-2.25c-.806.544-1.845.863-3.06.863-2.347 0-4.339-1.583-5.051-3.717L.956 13.039C2.441 15.983 5.483 18 9 18z"
            />
        </svg>
    );
}

export default function Login({ google, signup }: { google: boolean; signup: boolean }) {
    const { flash } = usePage();
    const platform = usePlatform();
    const form = useForm({ email: '', password: '', remember: inApp() });
    const [local, setLocal] = useState<{ email?: string; password?: string }>({});
    const err = { email: local.email ?? form.errors.email, password: local.password ?? form.errors.password };
    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!emailOk(form.data.email)) return setLocal({ email: t.auth.emailExample });
        if (form.data.password.length < 8) return setLocal({ password: t.auth.passwordHas8 });
        setLocal({});
        form.post('/login', { onFinish: () => form.reset('password') });
    };
    const title = t.auth.title;
    const fields = (
        <form onSubmit={submit} className="space-y-3" noValidate>
            {typeof flash.error === 'string' && (
                <p role="alert" className="flex items-center gap-1.5 text-destructive">
                    <CircleAlert className="size-4 shrink-0" />
                    {flash.error}
                </p>
            )}
            <IconField
                id="email"
                label={t.common.email}
                icon={AtSign}
                type="email"
                autoComplete="email"
                autoFocus
                value={form.data.email}
                onChange={(e) => form.setData('email', e.target.value)}
                error={err.email}
            />
            <IconField
                id="password"
                label={t.common.password}
                icon={LockKeyhole}
                type="password"
                autoComplete="current-password"
                value={form.data.password}
                onChange={(e) => form.setData('password', e.target.value)}
                error={err.password}
                aux={
                    <Link
                        href="/forgot-password"
                        className="text-[13px] font-semibold text-primary hover:underline max-md:py-3"
                    >
                        {t.auth.forgot}
                        <span className="sr-only"> {t.auth.forgotRest}</span>
                    </Link>
                }
            />
            <label className="flex items-center gap-2 text-sm">
                <Checkbox
                    checked={form.data.remember}
                    onCheckedChange={(checked) => form.setData('remember', checked)}
                />
                {t.auth.remember}
            </label>
            <Button
                type="submit"
                className={cn(
                    tall,
                    'w-full gap-2 rounded-xl bg-foreground text-[15px] font-bold text-background hover:bg-foreground/85',
                )}
                disabled={form.processing}
            >
                {t.common.logIn}
                {form.processing ? <Loader2 className="animate-spin" /> : <ArrowRight />}
            </Button>
            {/* Google refuses logins inside apps. A plain <a>: it needs a full page load. */}
            {google && !inApp() && (
                <Button
                    variant="outline"
                    className={cn(tall, 'w-full gap-2.5 rounded-xl bg-transparent text-[15px] font-semibold')}
                    nativeButton={false}
                    render={<a href={`/auth/google/redirect${form.data.remember ? '?remember=1' : ''}`} />}
                >
                    <GoogleLogo />
                    {t.auth.withGoogle}
                </Button>
            )}
        </form>
    );
    const links = (
        <>
            {signup && (
                <p>
                    {t.auth.newHere}{' '}
                    <Link href="/signup" className="font-semibold text-primary hover:underline max-md:py-2">
                        {t.common.createAccount}
                    </Link>
                </p>
            )}
            <p>
                {t.auth.gotCode}{' '}
                <Link href="/login/code" className="font-semibold text-primary hover:underline max-md:py-2">
                    {t.auth.withCode}
                </Link>
            </p>
            {inApp() && (
                <p>
                    {t.auth.wrongAddress} {/* The app catches this address and opens its connection page. */}
                    <a href="/connect" className="font-semibold text-primary hover:underline max-md:py-2">
                        {t.auth.changeServer}
                    </a>
                </p>
            )}
        </>
    );
    if (!isPauta(platform))
        return (
            <AuthLayout title={title}>
                {fields}
                <div className="space-y-1.5 text-muted-foreground">{links}</div>
            </AuthLayout>
        );
    return (
        <PautaStage
            title={title}
            footer={
                <>
                    {links}
                    <LanguagePicker className="bg-transparent text-[13px]" />
                </>
            }
        >
            {fields}
        </PautaStage>
    );
}
