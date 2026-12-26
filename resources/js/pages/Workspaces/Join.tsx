import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { InviteCodeForm } from '@/components/invite-code-form';
import { AuthLayout } from '@/layouts/auth-layout';
import { t } from '@/lang';

export default function Join() {
    return (
        <AuthLayout title={t.workspace.joinAnother} sub={t.workspace.joinSub}>
            <InviteCodeForm />
            <Link
                href="/home"
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
            >
                <ArrowLeft className="size-4" />
                {t.common.back}
            </Link>
        </AuthLayout>
    );
}
