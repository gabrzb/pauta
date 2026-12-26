import { Link, useForm, usePage } from '@inertiajs/react';
import { Users } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { ROLE_LABELS } from '@/lib/workspace';
import type { AuthUser, Role, Workspace } from '@/types';
import { t } from '@/lang';

interface InviteProps {
    invite: {
        code: string;
        workspace: Omit<Workspace, 'initials' | 'unread'>;
        initials: string;
        inviter: string;
        members: number;
        channels: number;
        role?: Role;
    } | null;
    auth: { user: AuthUser | null };
    [key: string]: unknown;
}

export default function Invite() {
    const { invite, auth } = usePage<InviteProps>().props;
    const form = useForm({});
    if (!invite)
        return (
            <AuthLayout title={t.workspace.inviteInvalid} sub={t.workspace.inviteInvalidSub}>
                <Button className="w-full" render={<Link href="/home" />}>
                    {t.workspace.goHome}
                </Button>
            </AuthLayout>
        );
    const ws = invite.workspace;
    const error = (form.errors as { invite?: string }).invite;
    return (
        <AuthLayout
            title={t.workspace.invitedYou(invite.inviter)}
            sub={
                invite.role === 'admin'
                    ? t.workspace.toAdminister(ws.name)
                    : t.workspace.toJoin(
                          ws.name,
                          t.common.peopleCount(invite.members),
                          t.common.channelCount(invite.channels),
                      )
            }
        >
            <div className="flex items-center gap-3 rounded-lg border bg-card p-3">
                <span className="flex size-11 items-center justify-center rounded-lg bg-primary font-bold text-primary-foreground">
                    {invite.initials}
                </span>
                <div>
                    <p className="font-semibold">{ws.name}</p>
                    <p className="flex items-center gap-1 text-xs text-muted-foreground">
                        <Users className="size-3" />
                        {t.common.memberCount(invite.members)}
                        {ws.domain && ` · ${ws.domain}`}
                    </p>
                </div>
            </div>
            {auth.user ? (
                <>
                    <Button
                        className="h-10 w-full"
                        disabled={form.processing}
                        onClick={() => form.post(`/invite/${encodeURIComponent(invite.code)}`)}
                    >
                        {t.workspace.accept}
                    </Button>
                    {error && (
                        <p role="alert" className="text-xs text-destructive">
                            {error}
                        </p>
                    )}
                    <p className="text-xs text-muted-foreground">
                        {t.workspace.joinAs(ROLE_LABELS[invite.role ?? 'guest'].toLowerCase())}
                    </p>
                </>
            ) : (
                <>
                    <Button
                        className="h-10 w-full"
                        render={<Link href={`/signup?invite=${encodeURIComponent(invite.code)}`} />}
                    >
                        {t.workspace.createAndAccept}
                    </Button>
                    <p className="text-xs text-muted-foreground">
                        {t.workspace.haveAccount}{' '}
                        <Link href="/login" className="font-semibold text-foreground underline">
                            {t.workspace.logInToAccept}
                        </Link>
                    </p>
                </>
            )}
        </AuthLayout>
    );
}
