import { Link, usePage } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { NewPasswordForm } from '@/components/new-password-form';
import { AuthLayout } from '@/layouts/auth-layout';
import { t } from '@/lang';

export default function ResetPassword({ token, email, valid }: { token: string; email: string; valid: boolean }) {
    const done = usePage().flash.reset === true;
    if (!valid && !done)
        return (
            <AuthLayout title={t.auth.linkExpired} sub={t.auth.linkExpiredSub}>
                <Button className="w-full" render={<Link href="/forgot-password" />}>
                    {t.auth.anotherLink}
                </Button>
            </AuthLayout>
        );
    if (done)
        return (
            <AuthLayout title={t.auth.passwordChanged} sub={t.auth.passwordChangedSub}>
                <Button className="w-full" render={<Link href="/login" />}>
                    {t.common.logIn}
                </Button>
            </AuthLayout>
        );
    return (
        <AuthLayout title={t.auth.newPasswordTitle} sub={t.auth.newPasswordSub}>
            <NewPasswordForm
                action="/reset-password"
                email={email}
                token={token}
                label={t.auth.newPassword}
                submit={t.auth.savePassword}
            />
        </AuthLayout>
    );
}
