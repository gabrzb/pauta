import { useState } from 'react';
import { MessageSquareReply, MoreHorizontal, Pencil, SmilePlus, Trash2 } from 'lucide-react';
import { EmojiPicker } from '@/components/emoji';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Textarea } from '@/components/ui/textarea';
import { cn } from '@/lib/utils';
import { AttachmentView } from './attachments';
import { submitsOnEnter, useAction } from './form';
import { Server, type Message } from './mygo';

const time = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' });
const day = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long' });

export const answers = (n: number) => (n === 1 ? '1 resposta' : `${n} respostas`);

/** What every message of a conversation needs to know of it. */
export interface Place {
    slug: string;
    me: string;
    people: Map<string, string>;
    can: Record<string, boolean>;
    archived: boolean;
    onChange: () => void;
}

export function Item({
    place,
    m,
    before,
    replies = 0,
    onThread,
}: {
    place: Place;
    m: Message;
    before?: Message;
    replies?: number;
    onThread?: () => void;
}) {
    const { slug, me, people, can, archived, onChange } = place;
    const { busy, error, run } = useAction();
    const [editing, setEditing] = useState(false);
    const [removing, setRemoving] = useState(false);
    const [open, setOpen] = useState(false);
    const nameOf = (id: string) => people.get(id) ?? 'Pessoa removida';
    const sent = new Date(m.ts);
    const newDay = !before || day.format(new Date(before.ts)) !== day.format(sent);
    const follows = !newDay && before.userId === m.userId && +sent - +new Date(before.ts) < 5 * 60_000;
    const canReact = can.react && !archived;
    const canChange = can.edit_own && !archived && m.userId === me;
    const change = (action: () => Promise<unknown>) => void run(() => action().then(onChange));
    const react = (emoji: string) => !busy && change(() => Server.react(slug, m.id, emoji));
    const icon = 'pointer-coarse:size-10';
    return (
        <>
            {newDay && <p className="px-4 pt-4 pb-1 text-center text-xs text-muted-foreground">{day.format(sent)}</p>}
            {/* Focusable so that a tap shows the actions where there is no hover. */}
            <article
                tabIndex={0}
                aria-label={`${nameOf(m.userId)}, ${time.format(sent)}`}
                className={cn(
                    'group relative px-4 outline-none hover:bg-accent/60 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset',
                    follows ? 'pt-0.5' : 'pt-3',
                )}
            >
                {!follows && (
                    <p className="flex items-baseline gap-2">
                        <span className="font-semibold">{nameOf(m.userId)}</span>
                        <time dateTime={m.ts} className="text-xs text-muted-foreground">
                            {time.format(sent)}
                        </time>
                    </p>
                )}
                {editing ? (
                    <Editor
                        text={m.text}
                        onCancel={() => setEditing(false)}
                        onSave={async (text) => {
                            await Server.edit(slug, m.id, text);
                            setEditing(false);
                            onChange();
                        }}
                    />
                ) : (
                    m.text && (
                        <p className="break-words whitespace-pre-wrap">
                            {m.text}
                            {m.edited && <span className="ml-1.5 text-xs text-muted-foreground">(editada)</span>}
                        </p>
                    )
                )}
                {m.attachments.map((a) => (
                    <AttachmentView key={a.id} slug={slug} a={a} />
                ))}
                {m.reactions.length > 0 && (
                    <div className="flex flex-wrap gap-1.5 py-1">
                        {m.reactions.map((r) => {
                            const names = r.users.map(nameOf).join(', ');
                            return (
                                <button
                                    key={r.emoji}
                                    type="button"
                                    aria-pressed={r.users.includes(me)}
                                    aria-label={`${r.emoji} ${names}`}
                                    title={names}
                                    disabled={!canReact || busy}
                                    className="flex h-6 items-center gap-1 rounded-full border bg-muted px-2 text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring aria-pressed:border-primary aria-pressed:bg-mention aria-pressed:font-semibold aria-pressed:text-primary pointer-coarse:h-9 pointer-coarse:px-3"
                                    onClick={() => react(r.emoji)}
                                >
                                    <span>{r.emoji}</span>
                                    {r.users.length}
                                </button>
                            );
                        })}
                    </div>
                )}
                {onThread && replies > 0 && (
                    <button
                        type="button"
                        className="rounded-md py-0.5 text-sm font-semibold text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring pointer-coarse:min-h-10"
                        onClick={onThread}
                    >
                        {answers(replies)}
                    </button>
                )}
                {error && (
                    <p role="alert" className="text-sm text-destructive">
                        {error}
                    </p>
                )}
                {!editing && (canReact || canChange || onThread) && (
                    <div
                        className={cn(
                            'absolute top-0 right-4 z-10 hidden rounded-lg border bg-popover p-0.5 shadow-sm group-focus-within:flex group-hover:flex',
                            // An open menu is anchored here: hiding the bar would send it to the corner.
                            open && 'flex',
                        )}
                    >
                        {canReact && (
                            <EmojiPicker
                                onPick={react}
                                onOpenChange={setOpen}
                                trigger={
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        className={icon}
                                        aria-label="Reagir"
                                        title="Reagir"
                                    />
                                }
                            >
                                <SmilePlus />
                            </EmojiPicker>
                        )}
                        {onThread && (
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                className={icon}
                                aria-label="Responder na thread"
                                title="Responder na thread"
                                onClick={onThread}
                            >
                                <MessageSquareReply />
                            </Button>
                        )}
                        {canChange && (
                            <DropdownMenu onOpenChange={setOpen}>
                                <DropdownMenuTrigger
                                    render={
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            className={icon}
                                            aria-label="Mais ações"
                                            title="Mais ações"
                                        />
                                    }
                                >
                                    <MoreHorizontal />
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end" className="w-48">
                                    {m.text && (
                                        <DropdownMenuItem onClick={() => setEditing(true)}>
                                            <Pencil />
                                            Editar
                                        </DropdownMenuItem>
                                    )}
                                    <DropdownMenuItem variant="destructive" onClick={() => setRemoving(true)}>
                                        <Trash2 />
                                        Excluir mensagem
                                    </DropdownMenuItem>
                                </DropdownMenuContent>
                            </DropdownMenu>
                        )}
                    </div>
                )}
            </article>
            <AlertDialog open={removing} onOpenChange={setRemoving}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Excluir esta mensagem?</AlertDialogTitle>
                        <AlertDialogDescription>
                            Ela some para todos{replies > 0 && `, junto com ${answers(replies)} da thread`}. Não dá para
                            desfazer.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancelar</AlertDialogCancel>
                        <AlertDialogAction
                            variant="destructive"
                            onClick={() => {
                                setRemoving(false);
                                change(() => Server.delete(slug, m.id));
                            }}
                        >
                            Excluir
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </>
    );
}

function Editor({
    text,
    onCancel,
    onSave,
}: {
    text: string;
    onCancel: () => void;
    onSave: (text: string) => Promise<void>;
}) {
    const [draft, setDraft] = useState(text);
    const { busy, error, submit } = useAction();
    return (
        <form className="space-y-2 py-1" onSubmit={submit(() => onSave(draft.trim()))}>
            <Textarea
                autoFocus
                className="max-h-60 min-h-10 resize-none"
                aria-label="Editar mensagem"
                maxLength={4000}
                value={draft}
                onFocus={(e) => e.target.setSelectionRange(draft.length, draft.length)}
                onChange={(e) => setDraft(e.target.value)}
                onKeyDown={(e) => {
                    if (e.key === 'Escape') onCancel();
                    if (!submitsOnEnter(e)) return;
                    e.preventDefault();
                    if (draft.trim()) e.currentTarget.form?.requestSubmit();
                }}
            />
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
            <div className="flex justify-end gap-2">
                <Button type="button" variant="outline" disabled={busy} onClick={onCancel}>
                    Cancelar
                </Button>
                <Button type="submit" disabled={busy || !draft.trim()}>
                    Salvar
                </Button>
            </div>
        </form>
    );
}
