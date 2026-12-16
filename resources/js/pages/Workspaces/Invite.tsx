import { Link, useForm, usePage } from '@inertiajs/react';
import { Users } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { ROLE_LABELS } from '@/lib/workspace';
import type { AuthUser, Role, Workspace } from '@/types';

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

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

export default function Invite() {
    const { invite, auth } = usePage<InviteProps>().props;
    const form = useForm({});
    if (!invite)
        return (
            <AuthLayout
                title="Convite inválido"
                sub="Esse link expirou ou já foi usado. Peça um novo a quem te convidou."
            >
                <Button className="w-full" render={<Link href="/onboarding/workspace" />}>
                    Criar um workspace
                </Button>
            </AuthLayout>
        );
    const ws = invite.workspace;
    const error = (form.errors as { invite?: string }).invite;
    return (
        <AuthLayout
            title={`${invite.inviter} te convidou`}
            sub={
                invite.role === 'admin'
                    ? `Para administrar o workspace ${ws.name}.`
                    : `Para entrar no workspace ${ws.name}, com ${plural(invite.members, 'pessoa', 'pessoas')} e ${plural(invite.channels, 'canal', 'canais')}.`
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
                        {plural(invite.members, 'membro', 'membros')}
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
                        Aceitar e entrar
                    </Button>
                    {error && (
                        <p role="alert" className="text-xs text-destructive">
                            {error}
                        </p>
                    )}
                    <p className="text-xs text-muted-foreground">
                        Você entra como {ROLE_LABELS[invite.role ?? 'guest'].toLowerCase()}. Seu nome e e-mail ficam
                        visíveis para a equipe.
                    </p>
                </>
            ) : (
                <>
                    <Button
                        className="h-10 w-full"
                        render={<Link href={`/signup?invite=${encodeURIComponent(invite.code)}`} />}
                    >
                        Criar conta e aceitar
                    </Button>
                    <p className="text-xs text-muted-foreground">
                        Já tem conta?{' '}
                        <Link href="/login" className="font-semibold text-foreground underline">
                            Entrar para aceitar
                        </Link>
                    </p>
                </>
            )}
        </AuthLayout>
    );
}
