import { useRef, useState } from 'react';
import { toast } from 'sonner';
import {
    AtSign,
    Bold,
    Code,
    Italic,
    Link2,
    List,
    ListOrdered,
    Paperclip,
    Plus,
    SendHorizontal,
    Smile,
    SquareCode,
    Strikethrough,
    UsersRound,
    X,
} from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { EmojiPicker } from '@/components/emoji';
import { IconAction } from '@/components/icon-action';
import { Button } from '@/components/ui/button';
import { usePlatform } from '@/lib/platform';
import { whisperTyping } from '@/lib/realtime';
import { formatSize, upload } from '@/lib/uploads';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';
import { useWorkspaceActions } from '@/lib/workspace-actions';
import type { Attachment } from '@/types';
import { t } from '@/lang';

const wrapWith = (el: HTMLTextAreaElement, a: string, b = a) => {
    const { selectionStart: s, selectionEnd: e, value } = el;
    return { value: value.slice(0, s) + a + value.slice(s, e) + b + value.slice(e), cursor: e + a.length };
};
type Pending = Attachment & { key: string; progress: number };

const kindOf = (f: File): Attachment['kind'] =>
    f.type.startsWith('image')
        ? 'image'
        : f.name.endsWith('.pdf')
          ? 'pdf'
          : /\.(xlsx?|csv|ods)$/.test(f.name)
            ? 'spreadsheet'
            : 'text';

export function Composer({
    convId,
    draftKey,
    initial = '',
    placeholder,
    onSubmit,
    onCancel,
    submitLabel = t.common.send,
    autoFocus,
    compact,
}: {
    convId?: string;
    draftKey?: string;
    initial?: string;
    placeholder: string;
    onSubmit: (text: string, files?: Attachment[]) => void;
    onCancel?: () => void;
    submitLabel?: string;
    autoFocus?: boolean;
    compact?: boolean;
}) {
    const s = useWorkspace();
    const act = useWorkspaceActions();
    const ref = useRef<HTMLTextAreaElement>(null);
    const fileRef = useRef<HTMLInputElement>(null);
    const [text, setText] = useState(draftKey ? (s.drafts[draftKey] ?? initial) : initial);
    const [files, setFiles] = useState<Pending[]>([]);
    const uploading = files.some((f) => !f.id);
    const { maxFileMb } = usePlatform();
    const canAttach = !!convId && s.can('attachments');
    const add = (list: File[]) => {
        for (const f of list) {
            if (f.size > maxFileMb * 1024 * 1024) {
                toast.error(t.chat.tooLarge(f.name, maxFileMb));
                continue;
            }
            const key = crypto.randomUUID();
            const patch = (change: Partial<Pending>) =>
                setFiles((x) => x.map((y) => (y.key === key ? { ...y, ...change } : y)));
            setFiles((x) => [...x, { key, id: '', name: f.name, size: f.size, kind: kindOf(f), progress: 0 }]);
            upload(s.ws, convId!, f, (progress) => patch({ progress }))
                .then((id) => patch({ id, progress: 100 }))
                .catch((e: Error) => {
                    toast.error(`${f.name}: ${e.message}`);
                    setFiles((x) => x.filter((y) => y.key !== key));
                });
        }
    };
    const [mention, setMention] = useState<string | null>(null);
    const matches =
        mention !== null
            ? [
                  ...(convId && s.conv(convId)?.kind === 'channel' && s.can('pin_and_channel_mention')
                      ? [{ text: t.chat.channelWord, name: `@${t.chat.channelWord}`, sub: t.chat.tellsEveryone }]
                      : []),
                  ...s.members.map((u) => ({ text: u.name, name: u.name, sub: u.title, user: u })),
                  ...s.groupHandles.map((g) => ({
                      text: g.handle,
                      name: `@${g.handle}`,
                      sub: t.chat.groupNamed(g.name),
                  })),
              ]
                  .filter((o) => `${o.name} ${o.sub}`.toLowerCase().includes(mention.toLowerCase()))
                  .slice(0, 6)
            : [];
    const [hi, setHi] = useState(0);

    const update = (v: string) => {
        setText(v);
        if (draftKey) act?.setDraft(draftKey, v);
        if (draftKey && !draftKey.startsWith('thread:') && v) whisperTyping(draftKey, s.me);
        const m = v.slice(0, ref.current?.selectionStart ?? v.length).match(/@([\p{L}\p{N} -]{0,20})$/u);
        setMention(m ? m[1] : null);
        setHi(0);
    };
    const fmt = (a: string, b?: string) => {
        const el = ref.current!;
        const r = wrapWith(el, a, b);
        update(r.value);
        requestAnimationFrame(() => (el.focus(), el.setSelectionRange(r.cursor, r.cursor)));
    };
    const pick = (o: { text: string }) => {
        const el = ref.current!;
        const before = text.slice(0, el.selectionStart).replace(/@[\p{L}\p{N} -]*$/u, `@${o.text} `);
        update(before + text.slice(el.selectionStart));
        setMention(null);
        el.focus();
    };
    const submit = () => {
        if ((!text.trim() && !files.length) || uploading) return;
        onSubmit(
            text.trim(),
            files.length ? files.map(({ id, name, size, kind }) => ({ id, name, size, kind })) : undefined,
        );
        // An edit keeps its text until the server accepts it.
        if (onCancel) return;
        setText('');
        setFiles([]);
    };

    return (
        <div className="relative">
            {matches.length > 0 && (
                <ul
                    role="listbox"
                    aria-label={t.chat.mention}
                    className="absolute bottom-full left-0 z-20 mb-1 w-72 rounded-lg border bg-popover p-1 shadow-md"
                >
                    {matches.map((o, i) => (
                        <li key={o.name} role="option" aria-selected={i === hi}>
                            <button
                                onMouseDown={(e) => (e.preventDefault(), pick(o))}
                                className={cn(
                                    'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left',
                                    i === hi && 'bg-accent',
                                )}
                            >
                                {'user' in o ? (
                                    <Avatar user={o.user} size={22} />
                                ) : (
                                    <UsersRound className="mx-[3px] size-4 shrink-0 text-muted-foreground" />
                                )}
                                <span className="font-medium whitespace-nowrap">{o.name}</span>
                                <span className="truncate text-xs text-muted-foreground">{o.sub}</span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            <div
                onDragOver={(e) => canAttach && e.dataTransfer.types.includes('Files') && e.preventDefault()}
                onDrop={(e) => {
                    if (!canAttach || !e.dataTransfer.files.length) return;
                    e.preventDefault();
                    add([...e.dataTransfer.files]);
                }}
                className={cn(
                    'relative rounded-lg border border-input bg-card focus-within:border-muted-foreground focus-within:ring-2 focus-within:ring-ring/25',
                    !compact &&
                        'max-md:flex max-md:flex-wrap max-md:items-end max-md:gap-1.5 max-md:border-0 max-md:bg-transparent max-md:focus-within:ring-0',
                )}
            >
                {!compact && (
                    <div
                        className="flex gap-0.5 border-b px-1.5 py-1 max-md:hidden"
                        role="toolbar"
                        aria-label={t.chat.formatting}
                    >
                        <IconAction label={t.chat.bold} onClick={() => fmt('**')}>
                            <Bold />
                        </IconAction>
                        <IconAction label={t.chat.italic} onClick={() => fmt('_')}>
                            <Italic />
                        </IconAction>
                        <IconAction label={t.chat.strike} onClick={() => fmt('~')}>
                            <Strikethrough />
                        </IconAction>
                        <IconAction label={t.chat.link} onClick={() => fmt('https://', '')}>
                            <Link2 />
                        </IconAction>
                        <IconAction label={t.chat.list} onClick={() => fmt('\n- ', '')}>
                            <List />
                        </IconAction>
                        <IconAction label={t.chat.numberedList} onClick={() => fmt('\n1. ', '')}>
                            <ListOrdered />
                        </IconAction>
                        <IconAction label={t.chat.code} onClick={() => fmt('`')}>
                            <Code />
                        </IconAction>
                        <IconAction label={t.chat.codeBlock} onClick={() => fmt('\n```\n', '\n```\n')}>
                            <SquareCode />
                        </IconAction>
                    </div>
                )}
                <label className="sr-only" htmlFor={`c-${draftKey ?? 'edit'}`}>
                    {placeholder}
                </label>
                <textarea
                    id={`c-${draftKey ?? 'edit'}`}
                    ref={ref}
                    autoFocus={autoFocus}
                    rows={compact ? 1 : 2}
                    value={text}
                    placeholder={placeholder}
                    onChange={(e) => update(e.target.value)}
                    onPaste={(e) => {
                        if (!canAttach || !e.clipboardData.files.length) return;
                        e.preventDefault();
                        add([...e.clipboardData.files]);
                    }}
                    onKeyDown={(e) => {
                        if (matches.length) {
                            if (e.key === 'ArrowDown')
                                return (e.preventDefault(), setHi((h) => (h + 1) % matches.length));
                            if (e.key === 'ArrowUp')
                                return (e.preventDefault(), setHi((h) => (h - 1 + matches.length) % matches.length));
                            if (e.key === 'Enter' || e.key === 'Tab') return (e.preventDefault(), pick(matches[hi]));
                            if (e.key === 'Escape') return (e.stopPropagation(), setMention(null));
                        }
                        if (e.key === 'Escape' && onCancel) return (e.stopPropagation(), onCancel());
                        if (e.key === 'Enter' && (e.ctrlKey || e.metaKey || (!e.shiftKey && s.prefs.enterSends))) {
                            e.preventDefault();
                            submit();
                        }
                        if (e.key === 'b' && (e.ctrlKey || e.metaKey)) {
                            e.preventDefault();
                            fmt('**');
                        }
                        if (e.key === 'i' && (e.ctrlKey || e.metaKey)) {
                            e.preventDefault();
                            fmt('_');
                        }
                    }}
                    className={cn(
                        'block max-h-60 w-full resize-none bg-transparent px-3 py-2.5 text-base outline-none md:text-[0.9375rem] placeholder:text-muted-foreground field-sizing-content',
                        compact && 'pr-20 max-md:pr-24',
                        !compact &&
                            'max-md:order-2 max-md:w-auto max-md:flex-1 max-md:rounded-3xl max-md:border max-md:border-input max-md:bg-card max-md:px-4',
                    )}
                />
                {files.length > 0 && (
                    <div className="flex flex-wrap gap-2 px-3 pb-2">
                        {files.map((f) => (
                            <span
                                key={f.key}
                                className="flex items-center gap-1.5 rounded-md border bg-muted px-2 py-1 text-xs"
                            >
                                <Paperclip className="size-3" />
                                {f.name}
                                <span className="text-muted-foreground" aria-live="polite">
                                    {f.id ? formatSize(f.size) : t.chat.uploading(f.progress)}
                                </span>
                                <button
                                    aria-label={t.chat.removeFile(f.name)}
                                    className="max-md:-my-1 max-md:-mr-2 max-md:p-3"
                                    onClick={() => setFiles((x) => x.filter((y) => y.key !== f.key))}
                                >
                                    <X className="size-3" />
                                </button>
                            </span>
                        ))}
                    </div>
                )}
                <div
                    className={cn(
                        'flex items-center justify-between px-1.5 pb-1.5',
                        !compact && 'max-md:contents',
                        compact && 'absolute right-1 bottom-0.5 max-md:pb-0',
                    )}
                >
                    <div
                        className={cn(
                            'flex gap-0.5 max-md:order-1',
                            !compact && 'max-md:pb-0.5',
                            !compact && canAttach && 'max-md:-ml-3',
                        )}
                    >
                        {canAttach && (
                            <IconAction label={t.chat.attach} onClick={() => fileRef.current?.click()}>
                                <Plus />
                            </IconAction>
                        )}
                        {!compact && (
                            <span className="contents max-md:hidden">
                                <IconAction label={t.chat.mention} onClick={() => fmt('@', '')}>
                                    <AtSign />
                                </IconAction>
                                <EmojiPicker
                                    onPick={(e) => fmt(e, '')}
                                    trigger={
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            aria-label={t.chat.emoji}
                                            title={t.chat.emoji}
                                        />
                                    }
                                >
                                    <Smile />
                                </EmojiPicker>
                            </span>
                        )}
                        <input
                            ref={fileRef}
                            type="file"
                            multiple
                            hidden
                            onChange={(e) => {
                                add([...(e.target.files ?? [])]);
                                e.target.value = '';
                            }}
                        />
                    </div>
                    <div className={cn('flex gap-1.5 max-md:order-3', onCancel && 'max-md:w-full max-md:justify-end')}>
                        {onCancel && (
                            <Button variant="outline" size="sm" onClick={onCancel}>
                                {t.common.cancel}
                            </Button>
                        )}
                        {compact ? (
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-label={submitLabel}
                                onClick={submit}
                                disabled={(!text.trim() && !files.length) || uploading}
                            >
                                <SendHorizontal />
                            </Button>
                        ) : (
                            <Button
                                size="sm"
                                className={cn(!onCancel && 'max-md:size-11 max-md:rounded-full')}
                                aria-label={submitLabel}
                                onClick={submit}
                                disabled={(!text.trim() && !files.length) || uploading}
                            >
                                {!onCancel && <SendHorizontal />}
                                <span className={cn(!onCancel && 'max-md:sr-only')}>{submitLabel}</span>
                            </Button>
                        )}
                    </div>
                </div>
            </div>
        </div>
    );
}
