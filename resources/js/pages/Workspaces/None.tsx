import { Link, router, usePage } from '@inertiajs/react';
import { LogOut } from 'lucide-react';
import { InviteCodeForm } from '@/components/invite-code-form';
import { Button, buttonVariants } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';
import { t } from '@/lang';

interface Props {
    employee: boolean;
    suspended: string[];
    [key: string]: unknown;
}

const logOut = (then?: string) => router.post('/logout', {}, { onSuccess: () => then && router.visit(then) });

export default function None() {
    const { employee, suspended } = usePage<Props>().props;

    if (suspended.length > 0)
        return (
            <AuthLayout title={t.workspace.suspended} sub={t.workspace.suspendedSub(suspended)}>
                <p className="text-muted-foreground">{t.workspace.suspendedHelp}</p>
                <Link href="/join" className={cn(buttonVariants({ variant: 'outline' }), 'h-10 w-full')}>
                    {t.workspace.joinAnother}
                </Link>
                <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                    <LogOut />
                    {t.common.logOut}
                </Button>
            </AuthLayout>
        );

    if (employee)
        return (
            <AuthLayout title={t.workspace.inactive} sub={t.workspace.inactiveSub}>
                <p className="text-muted-foreground">{t.workspace.inactiveHelp}</p>
                <Button className="h-10 w-full" onClick={() => logOut('/login/code')}>
                    {t.workspace.withAccessCode}
                </Button>
                <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                    <LogOut />
                    {t.common.logOut}
                </Button>
            </AuthLayout>
        );

    return (
        <AuthLayout title={t.workspace.none} sub={t.workspace.noneSub}>
            <InviteCodeForm />
            <Button variant="ghost" className="w-full" onClick={() => logOut()}>
                <LogOut />
                {t.common.logOut}
            </Button>
        </AuthLayout>
    );
}
