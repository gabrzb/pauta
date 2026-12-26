import { NewPasswordForm } from '@/components/new-password-form';
import { AuthLayout } from '@/layouts/auth-layout';
import { t } from '@/lang';

export default function SetPassword({ email }: { email: string }) {
    return (
        <AuthLayout
            title={t.auth.createPassword}
            sub={
                <>
                    {t.auth.nextTimesBefore} <strong className="text-foreground">{email}</strong>{' '}
                    {t.auth.nextTimesAfter}
                </>
            }
        >
            <NewPasswordForm
                action="/login/code/password"
                email={email}
                label={t.common.password}
                submit={t.auth.savePasswordAndLogIn}
            />
        </AuthLayout>
    );
}
