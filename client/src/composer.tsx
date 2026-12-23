import { useRef, useState } from 'react';
import { Loader2, Paperclip, SendHorizontal, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { formatSize } from '@/lib/uploads';
import { reason } from './form';
import { Server, type File } from './mygo';

const MAX_FILES = 10;

interface Picked extends File {
    uploaded?: number;
    error?: string;
}

export function Composer({
    slug,
    conversation,
    canAttach,
    placeholder,
    onSend,
}: {
    slug: string;
    conversation: string;
    canAttach: boolean;
    placeholder: string;
    onSend: (text: string, id: string, files: number[]) => Promise<void>;
}) {
    const [text, setText] = useState('');
    const [files, setFiles] = useState<Picked[]>([]);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string>();
    // The same message keeps its id until it goes through, so a retry never posts twice.
    const attempt = useRef({ message: '', id: '' });
    const field = useRef<HTMLTextAreaElement>(null);
    const ready = files.every((f) => f.uploaded) && (!!text.trim() || files.length > 0);

    const upload = async (file: Picked) => {
        const patch = (change: Partial<Picked>) =>
            setFiles((now) => now.map((f) => (f.id === file.id ? { ...f, ...change } : f)));
        patch({ error: undefined });
        try {
            patch({ uploaded: await Server.upload(slug, conversation, file.id) });
        } catch (err) {
            patch({ error: reason(err) });
        }
    };
    const attach = async () => {
        setError(undefined);
        try {
            const picked = await Server.pickFiles();
            if (files.length + picked.length > MAX_FILES)
                return setError(`Uma mensagem leva até ${MAX_FILES} arquivos.`);
            setFiles((now) => [...now, ...picked]);
            await Promise.all(picked.map(upload));
        } catch (err) {
            setError(reason(err));
        }
    };
    const send = async () => {
        const body = text.trim();
        if (!ready || busy) return;
        const ids = files.map((f) => f.uploaded!);
        const message = JSON.stringify([body, ids]);
        if (attempt.current.message !== message) attempt.current = { message, id: crypto.randomUUID() };
        setBusy(true);
        setError(undefined);
        try {
            await onSend(body, attempt.current.id, ids);
            attempt.current = { message: '', id: '' };
            setText((now) => (now.trim() === body ? '' : now));
            setFiles((now) => now.filter((f) => !files.some((sent) => sent.id === f.id)));
        } catch (err) {
            setError(reason(err));
        } finally {
            setBusy(false);
            field.current?.focus();
        }
    };
    return (
        <form
            className="border-t p-3"
            onSubmit={(e) => {
                e.preventDefault();
                void send();
            }}
        >
            {error && (
                <p role="alert" className="pb-2 text-sm text-destructive">
                    {error}
                </p>
            )}
            {files.length > 0 && (
                <ul aria-label="Anexos" className="max-h-40 overflow-y-auto pb-2">
                    {files.map((f) => (
                        <li key={f.id} className="flex min-h-10 items-center gap-2">
                            {f.uploaded || f.error ? (
                                <Paperclip className="size-4 shrink-0" />
                            ) : (
                                <Loader2 aria-label="Enviando" className="size-4 shrink-0 animate-spin" />
                            )}
                            <span className="min-w-0 flex-1">
                                <span className="block truncate">{f.name}</span>
                                {f.error && (
                                    <span role="alert" className="block text-sm text-destructive">
                                        {f.error}
                                    </span>
                                )}
                            </span>
                            {f.error ? (
                                <Button type="button" variant="outline" size="sm" onClick={() => void upload(f)}>
                                    Tentar de novo
                                </Button>
                            ) : (
                                <span className="shrink-0 text-xs text-muted-foreground">{formatSize(f.size)}</span>
                            )}
                            <Button
                                type="button"
                                variant="ghost"
                                size="icon-lg"
                                aria-label={`Remover ${f.name}`}
                                disabled={busy}
                                onClick={() => setFiles((now) => now.filter((other) => other.id !== f.id))}
                            >
                                <X />
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            <div className="flex items-end gap-2">
                {canAttach && (
                    <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="size-10"
                        aria-label="Anexar arquivos"
                        title="Anexar arquivos"
                        disabled={busy}
                        onClick={() => void attach()}
                    >
                        <Paperclip />
                    </Button>
                )}
                <Textarea
                    ref={field}
                    rows={1}
                    className="max-h-40 min-h-10 flex-1 resize-none"
                    aria-label={placeholder}
                    placeholder={placeholder}
                    maxLength={4000}
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                    onKeyDown={(e) => {
                        // On a phone Enter breaks the line, as its keyboard has no Shift+Enter.
                        if (e.key !== 'Enter' || e.shiftKey || e.nativeEvent.isComposing) return;
                        if (matchMedia('(pointer: coarse)').matches) return;
                        e.preventDefault();
                        void send();
                    }}
                />
                <Button type="submit" className="size-10" size="icon" aria-label="Enviar" disabled={busy || !ready}>
                    <SendHorizontal />
                </Button>
            </div>
        </form>
    );
}
