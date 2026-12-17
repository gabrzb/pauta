import {
    DateFilter,
    ExportButton,
    Pager,
    SearchFilter,
    SelectFilter,
    useFilters,
    type Page,
} from '@/components/table-tools';
import { Badge } from '@/components/ui/badge';

interface Line {
    id: number;
    created_at: string;
    actor: string;
    superadmin: boolean;
    description: string;
    /** Empty for an action on the platform itself. */
    workspace: string;
}

interface Props {
    lines: Page<Line>;
    /** `workspace` is 0 for all of them; the dates are days, as in 2026-12-31. */
    filters: { q: string; workspace: number; action: string; since: string; until: string };
    workspaces: { id: number; name: string }[];
    actions: { value: string; label: string }[];
}

const when = (at: string) => new Date(at).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

export default function History({ lines, filters, workspaces, actions }: Props) {
    const filter = useFilters('/superadmin/history', filters);

    return (
        <div className="space-y-5 p-4 md:p-8">
            <div>
                <h1 className="text-xl font-bold md:text-[22px]">Histórico</h1>
                <p className="text-muted-foreground">
                    Ações administrativas em todos os workspaces. Mensagens não aparecem aqui.
                </p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <SearchFilter label="Buscar pessoa ou e-mail" value={filters.q} onChange={(q) => filter({ q })} />
                <SelectFilter
                    label="Workspace"
                    all="Workspace: todos"
                    options={workspaces.map((w) => ({ value: String(w.id), label: w.name }))}
                    value={filters.workspace ? String(filters.workspace) : ''}
                    onChange={(id) => filter({ workspace: Number(id) })}
                />
                <SelectFilter
                    label="Ação"
                    all="Ação: todas"
                    options={actions}
                    value={filters.action}
                    onChange={(action) => filter({ action })}
                />
                <div className="flex flex-wrap gap-2">
                    {' '}
                    <DateFilter label="De" value={filters.since} onChange={(since) => filter({ since })} />
                    <DateFilter label="Até" value={filters.until} onChange={(until) => filter({ until })} />
                </div>{' '}
                <ExportButton path="/superadmin/history/export" filters={filters} />
            </div>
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
                        {lines.data.map((l) => (
                            <tr key={l.id} className="border-t">
                                <td className="px-4 py-2.5 whitespace-nowrap text-muted-foreground">
                                    {when(l.created_at)}
                                </td>
                                <td className="px-4">
                                    <span className="mr-2 font-semibold">{l.actor}</span>
                                    {l.superadmin && <Badge variant="outline">Superadmin</Badge>}
                                </td>
                                <td className="px-4 break-words">{l.description}</td>
                                <td className="px-4">{l.workspace || 'Plataforma'}</td>
                            </tr>
                        ))}
                        {lines.data.length === 0 && (
                            <tr className="border-t">
                                <td colSpan={4} className="px-4 py-6 text-muted-foreground">
                                    {Object.values(filters).some(Boolean)
                                        ? 'Nenhuma ação com esses filtros.'
                                        : 'Nenhuma ação registrada.'}
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pager page={lines} />
        </div>
    );
}
