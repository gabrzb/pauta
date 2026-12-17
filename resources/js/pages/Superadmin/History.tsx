import { Link, router } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { ROLE_LABELS } from '@/lib/workspace';
import type { Role } from '@/types';

interface Action {
    id: number;
    action: string;
    actor: string | null;
    workspace: string | null;
    target: string | null;
    data: Record<string, unknown>;
    created_at: string;
}

interface Props {
    actions: { data: Action[]; prev_page_url: string | null; next_page_url: string | null };
    workspaces: { id: number; name: string }[];
    /** The workspace the list is filtered by, or 0. */
    workspace: number;
}

const role = (value: unknown) => ROLE_LABELS[value as Role] ?? String(value);

function describe({ action, target, data }: Action): string {
    const who = target ?? 'uma pessoa';
    switch (action) {
        case 'admin.invited':
            return `Convidou ${String(data.email)} para administrar`;
        case 'role.changed':
            return `Mudou o perfil de ${who}: de ${role(data.from)} para ${role(data.to)}`;
        case 'member.removed':
            return `Removeu ${who}`;
        case 'member.blocked':
            return `Bloqueou ${who}`;
        case 'member.unblocked':
            return `Desbloqueou ${who}`;
        case 'access_code.issued':
            return `Gerou um código de acesso para ${who}`;
        case 'employees.added':
            return data.count === 1 ? 'Cadastrou 1 funcionário' : `Cadastrou ${String(data.count)} funcionários`;
        case 'group.created':
            return `Criou o grupo @${String(data.handle)}`;
        case 'group.deleted':
            return `Excluiu o grupo @${String(data.handle)}`;
        case 'profile.updated':
            return `Alterou as permissões do perfil ${role(data.role)}`;
        default:
            return action;
    }
}

const when = (at: string) => new Date(at).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

export default function History({ actions, workspaces, workspace }: Props) {
    return (
        <div className="space-y-5 p-4 md:p-8">
            <div>
                <h1 className="text-xl font-bold md:text-[22px]">Histórico</h1>
                <p className="text-muted-foreground">
                    Ações administrativas em todos os workspaces. Mensagens não aparecem aqui.
                </p>
            </div>
            <select
                aria-label="Workspace"
                value={workspace}
                onChange={(e) =>
                    router.get('/superadmin/history', e.target.value === '0' ? {} : { workspace: e.target.value }, {
                        preserveState: true,
                    })
                }
                className="h-8 max-w-full rounded-md border bg-card px-2 outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
                <option value={0}>Workspace: todos</option>
                {workspaces.map((w) => (
                    <option key={w.id} value={w.id}>
                        {w.name}
                    </option>
                ))}
            </select>
            {actions.data.length === 0 ? (
                <p className="border-t py-6 text-muted-foreground">Nenhuma ação registrada.</p>
            ) : (
                <div className="relative overflow-x-auto rounded-lg border bg-card">
                    <table className="w-full min-w-[720px] text-left">
                        <thead className="bg-muted text-xs text-muted-foreground">
                            <tr>
                                <th className="px-4 py-2 font-semibold">Quando</th>
                                <th className="px-4 font-semibold">Quem</th>
                                <th className="px-4 font-semibold">O que fez</th>
                                <th className="px-4 font-semibold">Workspace</th>
                            </tr>
                        </thead>
                        <tbody>
                            {actions.data.map((a) => (
                                <tr key={a.id} className="border-t">
                                    <td className="px-4 py-2.5 whitespace-nowrap text-muted-foreground">
                                        {when(a.created_at)}
                                    </td>
                                    <td className="px-4 font-semibold">{a.actor ?? 'Conta excluída'}</td>
                                    <td className="px-4">{describe(a)}</td>
                                    <td className="px-4">{a.workspace ?? 'Plataforma'}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            {(actions.prev_page_url || actions.next_page_url) && (
                <nav aria-label="Páginas" className="flex gap-2">
                    {actions.prev_page_url && (
                        <Button
                            variant="outline"
                            size="sm"
                            nativeButton={false}
                            render={<Link href={actions.prev_page_url} />}
                        >
                            Mais recentes
                        </Button>
                    )}
                    {actions.next_page_url && (
                        <Button
                            variant="outline"
                            size="sm"
                            nativeButton={false}
                            render={<Link href={actions.next_page_url} />}
                        >
                            Mais antigas
                        </Button>
                    )}
                </nav>
            )}
        </div>
    );
}
