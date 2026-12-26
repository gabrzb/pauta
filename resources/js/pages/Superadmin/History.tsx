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
import { locale, t } from '@/lang';

interface Line {
    id: number;
    created_at: string;
    actor: string;
    superadmin: boolean;
    description: string;
    workspace: string;
}

interface Props {
    lines: Page<Line>;
    filters: { q: string; workspace: number; action: string; since: string; until: string };
    workspaces: { id: number; name: string }[];
    actions: { value: string; label: string }[];
}

const when = (at: string) => new Date(at).toLocaleString(locale, { dateStyle: 'short', timeStyle: 'short' });

export default function History({ lines, filters, workspaces, actions }: Props) {
    const filter = useFilters('/superadmin/history', filters);

    return (
        <div className="space-y-5 p-4 md:p-8">
            <div>
                <h1 className="text-xl font-bold md:text-[22px]">{t.common.history}</h1>
                <p className="text-muted-foreground">{t.platform.historySub}</p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <SearchFilter label={t.platform.searchWho} value={filters.q} onChange={(q) => filter({ q })} />
                <SelectFilter
                    label="Workspace"
                    all={t.platform.allWorkspaces}
                    options={workspaces.map((w) => ({ value: String(w.id), label: w.name }))}
                    value={filters.workspace ? String(filters.workspace) : ''}
                    onChange={(id) => filter({ workspace: Number(id) })}
                />
                <SelectFilter
                    label={t.platform.action}
                    all={t.platform.allActions}
                    options={actions}
                    value={filters.action}
                    onChange={(action) => filter({ action })}
                />
                <div className="flex flex-wrap gap-2 max-md:w-full">
                    {' '}
                    <DateFilter label={t.platform.from} value={filters.since} onChange={(since) => filter({ since })} />
                    <DateFilter
                        label={t.platform.until}
                        value={filters.until}
                        onChange={(until) => filter({ until })}
                    />
                </div>{' '}
                <ExportButton path="/superadmin/history/export" filters={filters} />
            </div>
            <div className="relative overflow-x-auto rounded-lg border bg-card">
                <table className="stack-table w-full text-left md:min-w-[720px]">
                    <thead className="bg-muted text-xs text-muted-foreground">
                        <tr>
                            <th className="px-4 py-2 font-semibold">{t.platform.when}</th>
                            <th className="px-4 font-semibold">{t.platform.who}</th>
                            <th className="px-4 font-semibold">{t.platform.what}</th>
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
                                <td data-cell="main" className="px-4 break-words">
                                    {l.description}
                                </td>
                                <td className="px-4">{l.workspace || t.platform.platform}</td>
                            </tr>
                        ))}
                        {lines.data.length === 0 && (
                            <tr className="border-t">
                                <td colSpan={4} className="px-4 py-6 text-muted-foreground">
                                    {Object.values(filters).some(Boolean)
                                        ? t.platform.noActionsFiltered
                                        : t.platform.noActions}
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
