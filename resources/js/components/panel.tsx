import { Link, router, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import type { Message } from '@/types';
import { Check, Mail, MessageCircle, MessageSquareLock, Minus, Pin, Settings, UserPlus, Users } from 'lucide-react';
import { ROLE_LABELS, openDm, useWorkspace, useWorkspaceActions } from '@/lib/workspace';
import { Button } from '@/components/ui/button';
import {
    Avatar,
    AttachmentCard,
    Composer,
    MessageList,
    MessageRow,
    PresenceDot,
    RichText,
    hhmm,
} from '@/components/chat';
import { PeoplePicker } from '@/components/people-picker';
import { CloseButton } from '@/components/shell';
import { Checkbox } from '@/components/ui/checkbox';

function Head({ title, sub, onClose }: { title: string; sub?: ReactNode; onClose: () => void }) {
    return (
        <header className="flex h-13 shrink-0 items-center justify-between border-b pr-2 pl-4">
            <div>
                <h2 className="text-[0.95rem] font-bold">{title}</h2>
                {sub && <p className="text-xs text-muted-foreground">{sub}</p>}
            </div>
            <CloseButton onClick={onClose} />
        </header>
    );
}

function Thread({ id, onClose }: { id: string; onClose: () => void }) {
    const s = useWorkspace();
    const root = s.messages.find((m) => m.id === id);
    const act = useWorkspaceActions();
    const [alsoSend, setAlsoSend] = useState(false);
    if (!root)
        return (
            <>
                <Head title="Thread" onClose={onClose} />
                <p className="p-4 text-muted-foreground">Esta mensagem foi excluída.</p>
            </>
        );
    const replies = s.messages.filter((m) => m.parentId === id);
    const conv = s.conv(root.convId)!;
    return (
        <>
            <Head title="Thread" sub={conv.kind === 'canal' ? `#${conv.name}` : conv.name} onClose={onClose} />
            <div className="min-h-0 flex-1 overflow-y-auto py-2">
                <MessageRow m={root} inThread />
                <div className="flex items-center gap-2 px-4 py-2 text-xs text-muted-foreground">
                    {replies.length} {replies.length === 1 ? 'resposta' : 'respostas'}
                    <span className="h-px flex-1 bg-border" />
                </div>
                <MessageList list={replies} inThread />
            </div>
            {act && (
                <div className="space-y-2 p-3">
                    <Composer
                        compact
                        convId={root.convId}
                        draftKey={`thread:${id}`}
                        placeholder="Responder…"
                        // The files go with the reply only: an upload belongs to one message.
                        onSubmit={(t, f) => (
                            act.send(root.convId, t, id, f),
                            alsoSend && t && act.send(root.convId, t, undefined)
                        )}
                    />
                    <label className="flex items-center gap-2 text-xs text-muted-foreground">
                        <Checkbox checked={alsoSend} onCheckedChange={(v) => setAlsoSend(!!v)} />
                        Também enviar para {conv.kind === 'canal' ? `#${conv.name}` : 'a conversa'}
                    </label>
                </div>
            )}
        </>
    );
}

function Profile({ id, onClose }: { id: string; onClose: () => void }) {
    const s = useWorkspace();
    const u = s.user(id);
    return (
        <>
            <Head title="Perfil" onClose={onClose} />
            <div className="flex-1 overflow-y-auto p-5">
                <Avatar user={u} size={96} className="text-3xl" />
                <h3 className="mt-4 text-xl font-bold">{u.name}</h3>
                <p className="text-muted-foreground">{u.title}</p>
                <p className="mt-2 flex items-center gap-2">
                    <PresenceDot presence={u.presence} />
                    {u.presence === 'online' ? 'Ativo' : u.presence === 'ausente' ? 'Ausente' : `Visto ${u.lastSeen}`}
                </p>
                {u.status && <p className="mt-1 text-muted-foreground">{u.status}</p>}
                <div className="mt-5 flex gap-2">
                    {u.id !== s.me.id && (
                        <Button onClick={() => openDm(s.ws, u.id)}>
                            <MessageCircle />
                            Mensagem
                        </Button>
                    )}
                    {u.id === s.me.id && (
                        <Button variant="outline" render={<Link href={`/w/${s.ws}/profile`} />}>
                            Editar perfil
                        </Button>
                    )}
                </div>
                <dl className="mt-6 space-y-3 border-t pt-4">
                    <div className="flex gap-3">
                        <Mail className="mt-0.5 size-4 text-muted-foreground" />
                        <div>
                            <dt className="text-xs text-muted-foreground">E-mail</dt>
                            <dd>
                                <a className="text-primary hover:underline" href={`mailto:${u.email}`}>
                                    {u.email}
                                </a>
                            </dd>
                        </div>
                    </div>
                    <div className="flex gap-3">
                        <Users className="mt-0.5 size-4 text-muted-foreground" />
                        <div>
                            <dt className="text-xs text-muted-foreground">Função no workspace</dt>
                            <dd>{u.role && ROLE_LABELS[u.role]}</dd>
                        </div>
                    </div>
                </dl>
            </div>
        </>
    );
}

function Details({ id, onClose }: { id: string; onClose: () => void }) {
    const s = useWorkspace();
    const c = s.conv(id);
    if (!c)
        return (
            <>
                <Head title="Detalhes" onClose={onClose} />
                <p className="p-4 text-muted-foreground">Conversa não encontrada.</p>
            </>
        );
    // The page sends every pinned message, not only those among the loaded ones.
    const sent = usePage<{ pinned?: Message[] }>().props.pinned;
    const pinned = sent ?? s.messages.filter((m) => m.convId === id && m.pinned);
    const canAdd =
        c.kind === 'canal' && !c.archived && c.members.includes(s.me.id) && s.me.role !== 'guest' && !s.isRestricted;
    const files = s.messages.filter((m) => m.convId === id && m.attachments).flatMap((m) => m.attachments!);
    return (
        <>
            <Head title={c.kind === 'canal' ? `#${c.name}` : c.name} sub="Detalhes" onClose={onClose} />
            <div className="flex-1 space-y-6 overflow-y-auto p-4">
                {c.description && (
                    <section>
                        <h3 className="mb-1 text-xs font-semibold text-muted-foreground">Sobre</h3>
                        <p className="leading-relaxed">{c.description}</p>
                    </section>
                )}
                {s.isRestricted && <AccessCard />}
                <section>
                    <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold text-muted-foreground">
                        <Pin className="size-3" />
                        Fixadas · {pinned.length}
                    </h3>
                    {pinned.length ? (
                        pinned.map((m) => (
                            <div key={m.id} className="mb-2 rounded-lg border bg-card p-2.5">
                                <p className="mb-1 text-xs text-muted-foreground">
                                    <strong className="text-foreground">{s.user(m.userId).name}</strong> · {hhmm(m.ts)}
                                </p>
                                <div className="line-clamp-3">
                                    <RichText text={m.text} />
                                </div>
                            </div>
                        ))
                    ) : (
                        <p className="text-muted-foreground">
                            Nada fixado
                            {s.can('pin_and_channel_mention') ? '. Use “Fixar no canal” no menu de uma mensagem.' : '.'}
                        </p>
                    )}
                </section>
                <section>
                    <div className="mb-2 flex items-center justify-between">
                        <h3 className="text-xs font-semibold text-muted-foreground">Membros · {c.members.length}</h3>
                        {canAdd && (
                            <PeoplePicker
                                trigger={<Button variant="outline" size="xs" />}
                                title={`Adicionar pessoas a #${c.name}`}
                                description="Elas veem o histórico do canal."
                                submitLabel={() => 'Adicionar'}
                                allow={(u) => u.role !== 'messages_only' && !c.members.includes(u.id)}
                                onSubmit={(ids) =>
                                    router.post(
                                        `/w/${s.ws}/c/${id}/people`,
                                        { user_ids: ids.map(Number) },
                                        { preserveScroll: true, preserveState: true },
                                    )
                                }
                            >
                                <UserPlus />
                                Adicionar
                            </PeoplePicker>
                        )}
                    </div>
                    <ul className="space-y-1">
                        {c.members.map((m) => {
                            const u = s.user(m);
                            return (
                                <li key={m} className="flex items-center gap-2.5">
                                    <Avatar user={u} size={26} />
                                    <span className="flex-1">{u.name}</span>
                                    <PresenceDot presence={u.presence} />
                                </li>
                            );
                        })}
                    </ul>
                </section>
                {files.length > 0 && (
                    <section>
                        <h3 className="mb-1 text-xs font-semibold text-muted-foreground">Arquivos · {files.length}</h3>
                        {files.map((f) => (
                            <AttachmentCard key={f.id} a={f} />
                        ))}
                    </section>
                )}
                {c.kind === 'canal' && !s.isRestricted && (
                    <Button variant="outline" render={<Link href={`/w/${s.ws}/c/${id}/settings`} />}>
                        <Settings />
                        Configurar canal
                    </Button>
                )}
            </div>
        </>
    );
}

function AccessCard() {
    const s = useWorkspace();
    const owner = s.myGroup ? s.user(s.myGroup.owner) : null;
    const rules: [boolean, string][] = [
        [true, 'Enviar e responder mensagens'],
        [s.can('attachments'), 'Enviar fotos e arquivos'],
        [s.can('react'), 'Reagir a mensagens'],
        [s.can('dm_any'), 'Iniciar DM com qualquer pessoa'],
        [s.can('browse_channels'), 'Entrar em outros canais'],
        [s.can('edit_own'), 'Editar ou excluir mensagens enviadas'],
    ];
    return (
        <section className="space-y-2 rounded-lg bg-muted p-3">
            <h3 className="flex items-center gap-1.5 font-bold">
                <MessageSquareLock className="size-4" />
                Seu perfil: Só mensagens
            </h3>
            <ul className="space-y-1.5 text-xs">
                {rules.map(([ok, t]) => (
                    <li
                        key={t}
                        className={ok ? 'flex items-center gap-2' : 'flex items-center gap-2 text-muted-foreground'}
                    >
                        {ok ? <Check className="size-3.5 text-success" /> : <Minus className="size-3.5" />}
                        {t}
                        <span className="sr-only">{ok ? ': permitido' : ': não permitido'}</span>
                    </li>
                ))}
            </ul>
            {owner && (
                <p className="text-xs font-semibold text-primary">Precisa de mais acesso? Fale com {owner.name}.</p>
            )}
        </section>
    );
}

export function RightPanel({ spec, onClose }: { spec: string; onClose: () => void }) {
    const [kind, id] = spec.split(':');
    if (kind === 'thread') return <Thread id={id} onClose={onClose} />;
    if (kind === 'perfil') return <Profile id={id} onClose={onClose} />;
    return <Details id={id} onClose={onClose} />;
}
