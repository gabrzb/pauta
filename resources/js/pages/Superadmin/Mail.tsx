import { router } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { MailFromField, MailServerFields, STARTTLS, useMailForm } from '@/components/mail-form';
import { Button } from '@/components/ui/button';
import { Section } from '@/components/setting-row';
import { t } from '@/lang';

interface Props {
    mail: {
        host: string | null;
        port: number;
        username: string | null;
        from: string | null;
        has_password: boolean;
    };
}

export default function Mail({ mail }: Props) {
    const form = useMailForm(mail);

    return (
        <form
            className="p-4 md:p-8"
            noValidate
            autoComplete="off"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/superadmin/mail', { preserveScroll: true, onSuccess: () => form.reset('password') });
            }}
        >
            <div className="space-y-1 pb-5">
                <h1 className="text-xl font-bold md:text-[22px]">{t.common.email}</h1>
                <p className="text-muted-foreground">
                    {mail.host ? t.platform.mailThrough(mail.host) : t.platform.mailInstallation}
                </p>
            </div>
            <Section title={t.platform.smtp} desc={STARTTLS}>
                <MailServerFields form={form} hasPassword={mail.has_password} />
            </Section>
            <Section title={t.platform.sender} desc={t.platform.senderDesc}>
                <MailFromField form={form} />
            </Section>
            <div className="flex flex-wrap items-center gap-4 border-t pt-5">
                <Button type="submit" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    {form.processing ? t.setup.testing : t.setup.testAndSave}
                </Button>
                {mail.host && (
                    <Button
                        type="button"
                        variant="outline"
                        disabled={form.processing}
                        onClick={() =>
                            router.delete('/superadmin/mail', { preserveScroll: true, preserveState: false })
                        }
                    >
                        {t.platform.mailReset}
                    </Button>
                )}
                <p className="text-xs text-muted-foreground">{t.platform.mailHelp}</p>
            </div>
        </form>
    );
}
