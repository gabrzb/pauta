import { Link, router, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import type { Attachment, Conversation, Message } from '@/types';
import {
    Check,
    Loader2,
    Mail,
    MessageCircle,
    MessageSquareLock,
    Minus,
    Pin,
    Settings,
    UserPlus,
    Users,
} from 'lucide-react';
import { convLabel, openDm, ROLE_LABELS, usePanel, useWorkspace } from '@/lib/workspace';
import { useWorkspaceActions } from '@/lib/workspace-actions';
import { Button } from '@/components/ui/button';
import { AttachmentCard, ImageViewer, fileIcon } from '@/components/attachments';
import { Avatar, PresenceDot } from '@/components/avatar';
import { Composer } from '@/components/composer';
import { MessageList, MessageRow, threadOf } from '@/components/messages';
import { RichText } from '@/components/rich-text';
import { hhmm, shortDay } from '@/lib/dates';
import { Monogram } from '@/components/monogram';
import { PeoplePicker } from '@/components/people-picker';
import { Pager, type Page } from '@/components/table-tools';
import { CloseButton } from '@/components/icon-action';
import { MESSAGE_PROPS } from '@/lib/realtime';
import { Checkbox } from '@/components/ui/checkbox';
import { newTab } from '@/lib/platform';
import { formatSize } from '@/lib/uploads';
import { t } from '@/lang';

function Head({ title, sub, onClose }: { title: string; sub?: ReactNode; onClose: () => void }) {
    return (
        <header className="flex h-13 max-md:h-14 shrink-0 items-center justify-between border-b pr-2 pl-4">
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
    const [, openPanel] = usePanel();
    const { olderReplies = 0, newerReplies = false } = usePage<{ olderReplies?: number; newerReplies?: boolean }>()
        .props;
    const [alsoSend, setAlsoSend] = useState(false);
    const [loadingOlder, setLoadingOlder] = useState(false);
    if (!root)
        return (
            <>
                <Head title={t.chat.thread} onClose={onClose} />
                <p className="p-4 text-muted-foreground">{t.chat.messageDeleted}</p>
            </>
        );
    const replies = s.messages.filter((m) => m.parentId === id);
    const { total } = threadOf(root, s.messages);
    const conv = s.conv(root.convId)!;
    return (
        <>
            <Head title={t.chat.thread} sub={convLabel(conv)} onClose={onClose} />
            <div className="min-h-0 flex-1 overflow-y-auto py-2">
                <MessageRow m={root} inThread />
                <div className="flex items-center gap-2 px-4 py-2 text-xs text-muted-foreground">
                    {t.chat.replies(total)}
                    <span className="h-px flex-1 bg-border" />
                </div>
                {olderReplies > 0 && (
                    <div className="flex justify-center py-2">
                        <Button
                            variant="outline"
                            size="sm"
                            disabled={loadingOlder}
                            onClick={() =>
                                router.reload({
                                    data: { reply: olderReplies },
                                    only: MESSAGE_PROPS,
                                    onStart: () => setLoadingOlder(true),
                                    onFinish: () => setLoadingOlder(false),
                                })
                            }
                        >
                            {loadingOlder && <Loader2 className="animate-spin" />}
                            {t.chat.olderReplies}
                        </Button>
                    </div>
                )}
                <MessageList list={replies} inThread />
                {newerReplies && (
                    <div className="flex justify-center py-2">
                        <Button variant="outline" size="sm" onClick={() => openPanel(`thread:${id}`)}>
                            {t.chat.latestReplies}
                        </Button>
                    </div>
                )}
            </div>
            {act && (
                <div className="space-y-2 p-3 max-md:px-4">
                    <Composer
                        compact
                        convId={root.convId}
                        draftKey={`thread:${id}`}
                        placeholder={t.chat.replyPlaceholder}
                        onSubmit={(t, f) => {
                            const send = () => {
                                act.send(root.convId, t, id, f);
                                if (alsoSend && t) act.send(root.convId, t, undefined, undefined, undefined, true);
                            };
                            if (newerReplies) openPanel(`thread:${id}`, send);
                            else send();
                        }}
                    />
                    <label className="flex items-center gap-2 text-xs text-muted-foreground">
                        <Checkbox checked={alsoSend} onCheckedChange={(v) => setAlsoSend(!!v)} />
                        {t.chat.alsoSend(conv.kind === 'channel' ? `#${conv.name}` : t.chat.theConversation)}
                    </label>
                </div>
            )}
        </>
    );
}

function Profile({ id, onClose }: { id: string; onClose: () => void }) {
    const s = useWorkspace();
    const u = s.user(id);
    const open = s.conv(s.openId ?? '');
    const here = open?.kind === 'dm' && open.members.includes(id) && id !== s.me.id;
    return (
        <>
            <Head title={t.common.profile} onClose={onClose} />
            <div className="flex-1 space-y-4.5 overflow-y-auto p-5">
                <Avatar user={u} size={88} className="rounded-[14px] text-[28px]!" />
                <div className="text-[13px] text-muted-foreground">
                    <h3 className="text-lg font-bold text-foreground">{u.name}</h3>
                    <p>{[u.title, s.workspace.name].filter(Boolean).join(' · ')}</p>
                    <p className="mt-1 flex items-center gap-1.5">
                        <PresenceDot presence={u.presence} />
                        {u.presence === 'online' ? t.workspace.active : t.chat.seen(u.lastSeen)}
                    </p>
                    {u.status && <p className="mt-1">{u.status}</p>}
                </div>
                {u.id === s.me.id ? (
                    <Button variant="outline" render={<Link href={`/w/${s.ws}/profile?edit`} />}>
                        {t.chat.editProfile}
                    </Button>
                ) : (
                    !here && (
                        <Button onClick={() => openDm(s.ws, u.id)}>
                            <MessageCircle />
                            {t.common.message}
                        </Button>
                    )
                )}
                {here && <InThisDm person={id} />}
                <dl className="space-y-3 border-t pt-4">
                    <div className="flex gap-3">
                        <Mail className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                        <div className="min-w-0 break-words">
                            <dt className="text-xs text-muted-foreground">{t.common.email}</dt>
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
                            <dt className="text-xs text-muted-foreground">{t.chat.workspaceRole}</dt>
                            <dd>{u.role && ROLE_LABELS[u.role]}</dd>
                        </div>
                    </div>
                </dl>
            </div>
        </>
    );
}

type SharedFile = Attachment & Pick<Message, 'userId' | 'convId' | 'ts'>;

function InThisDm({ person }: { person: string }) {
    const s = useWorkspace();
    const { common = [], files = [] } = usePage<{ common?: string[]; files?: SharedFile[] }>().props;
    const [viewing, setViewing] = useState<SharedFile>();
    const heading = 'text-xs font-bold text-muted-foreground';
    return (
        <>
            {common.length > 1 && (
                <section className="space-y-2 border-t pt-3.5">
                    <h4 className={heading}>{t.chat.sharedWorkspaces}</h4>
                    <ul className="space-y-2">
                        {common.map((ws) => (
                            <li key={ws} className="flex items-center gap-2 text-[13px]">
                                <Monogram ws={ws} />
                                <span className="min-w-0 flex-1 truncate">
                                    {s.workspaces.find((w) => w.id === ws)?.name}
                                </span>
                                {ws === s.ws ? (
                                    <span className="text-xs text-muted-foreground">{t.chat.thisConversation}</span>
                                ) : (
                                    <button
                                        onClick={() => openDm(ws, person)}
                                        className="rounded text-xs text-muted-foreground outline-none hover:text-foreground hover:underline focus-visible:ring-2 focus-visible:ring-ring"
                                    >
                                        {t.chat.openDm}
                                    </button>
                                )}
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            {files.length > 0 && (
                <section className="space-y-2 border-t pt-3.5">
                    <h4 className={heading}>{t.chat.filesHere}</h4>
                    {viewing && <ImageViewer a={viewing} by={viewing} onClose={() => setViewing(undefined)} />}
                    <ul className="space-y-2">
                        {files.slice(0, 5).map((f) => {
                            const Icon = fileIcon[f.kind];
                            return (
                                <li key={f.id}>
                                    <a
                                        href={`/w/${s.ws}/files/${f.id}`}
                                        {...newTab}
                                        onClick={(e) => f.kind === 'image' && (e.preventDefault(), setViewing(f))}
                                        className="group flex items-center gap-2.5 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                    >
                                        <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted">
                                            <Icon className="size-3.5" />
                                        </span>
                                        <span className="min-w-0">
                                            <span className="block truncate text-[13px] font-semibold group-hover:underline">
                                                {f.name}
                                            </span>
                                            <span className="block text-xs text-muted-foreground">
                                                {formatSize(f.size)} · {shortDay(f.ts)}
                                            </span>
                                        </span>
                                    </a>
                                </li>
                            );
                        })}
                    </ul>
                </section>
            )}
        </>
    );
}

function Pinned() {
    const s = useWorkspace();
    const { pinned } = usePage<{ pinned?: Page<Message> }>().props;
    return (
        <section>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold text-muted-foreground">
                <Pin className="size-3" />
                {t.chat.pinnedCount(pinned?.total ?? 0)}
            </h3>
            {pinned?.total ? (
                pinned.data.map((m) => (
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
                    {s.can('pin_and_channel_mention') ? t.chat.nothingPinnedHelp : t.chat.nothingPinned}
                </p>
            )}
            {(pinned?.prev_page_url || pinned?.next_page_url) && <Pager page={pinned} preserveState />}
        </section>
    );
}

function Details({ id, onClose }: { id: string; onClose: () => void }) {
    const s = useWorkspace();
    const { conversation: c, files = [] } = usePage<{ conversation?: Conversation; files?: SharedFile[] }>().props;
    if (c?.id !== id)
        return (
            <>
                <Head title={t.chat.details} onClose={onClose} />
                <p className="p-4 text-muted-foreground">{t.chat.conversationNotFound}</p>
            </>
        );
    const canAdd =
        c.kind === 'channel' && !c.archived && c.members.includes(s.me.id) && s.me.role !== 'guest' && !s.isRestricted;
    return (
        <>
            <Head title={convLabel(c)} sub={t.chat.details} onClose={onClose} />
            <div className="flex-1 space-y-6 overflow-y-auto p-4">
                {c.description && (
                    <section>
                        <h3 className="mb-1 text-xs font-semibold text-muted-foreground">{t.chat.about}</h3>
                        <p className="leading-relaxed">{c.description}</p>
                    </section>
                )}
                {s.isRestricted && <AccessCard />}
                <Pinned />
                <section>
                    <div className="mb-2 flex items-center justify-between">
                        <h3 className="text-xs font-semibold text-muted-foreground">
                            {t.chat.membersCount(c.memberCount)}
                        </h3>
                        {canAdd && (
                            <PeoplePicker
                                trigger={<Button variant="outline" size="xs" />}
                                title={t.chat.addPeopleTo(c.name)}
                                description={t.chat.theySeeHistory}
                                submitLabel={() => t.common.add}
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
                                {t.common.add}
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
                        <h3 className="mb-1 text-xs font-semibold text-muted-foreground">{t.chat.recentFiles}</h3>
                        {files.map((f) => (
                            <AttachmentCard
                                key={f.id}
                                a={f}
                                by={f}
                                m={s.messages.find((m) => m.attachments?.some((a) => a.id === f.id))}
                            />
                        ))}
                    </section>
                )}
                {c.kind === 'channel' && !s.isRestricted && (
                    <Button variant="outline" render={<Link href={`/w/${s.ws}/c/${id}/settings`} />}>
                        <Settings />
                        {t.chat.channelSettings}
                    </Button>
                )}
            </div>
        </>
    );
}

function AccessCard() {
    const s = useWorkspace();
    const rules: [boolean, string][] = [
        [true, t.chat.can.send],
        [s.can('attachments'), t.chat.can.attach],
        [s.can('react'), t.chat.can.react],
        [s.can('dm_any'), t.chat.can.dm_anyone],
        [s.can('browse_channels'), t.chat.can.browse],
        [s.can('edit_own'), t.chat.can.edit],
    ];
    return (
        <section className="space-y-2 rounded-lg bg-muted p-3">
            <h3 className="flex items-center gap-1.5 font-bold">
                <MessageSquareLock className="size-4" />
                {t.chat.yourProfile}
            </h3>
            <ul className="space-y-1.5 text-xs">
                {rules.map(([ok, rule]) => (
                    <li
                        key={rule}
                        className={ok ? 'flex items-center gap-2' : 'flex items-center gap-2 text-muted-foreground'}
                    >
                        {ok ? <Check className="size-3.5 text-success" /> : <Minus className="size-3.5" />}
                        {rule}
                        <span className="sr-only">{ok ? t.chat.allowed : t.chat.notAllowed}</span>
                    </li>
                ))}
            </ul>
        </section>
    );
}

export function RightPanel({ spec, onClose }: { spec: string; onClose: () => void }) {
    const [kind, id] = spec.split(':');
    if (kind === 'thread') return <Thread key={id} id={id} onClose={onClose} />;
    if (kind === 'profile') return <Profile id={id} onClose={onClose} />;
    if (kind === 'pinned')
        return (
            <>
                <Head title={t.chat.pinnedMessages} onClose={onClose} />
                <div className="flex-1 overflow-y-auto p-4">
                    <Pinned />
                </div>
            </>
        );
    return <Details id={id} onClose={onClose} />;
}
