import { ArrowLeft, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Composer } from './composer';
import { LoadError, useStickToEnd } from './log';
import { answers, Item, type Place } from './message';
import type { Message } from './mygo';

/** A message and its replies, beside the conversation or, on a phone, in its place. */
export function Thread({
    place,
    conversation,
    root,
    replies,
    error,
    onRetry,
    onSend,
    onClose,
}: {
    place: Place;
    conversation: string;
    root: Message;
    replies: Message[];
    error?: string;
    onRetry: () => void;
    onSend: (text: string, id: string, files: number[]) => Promise<void>;
    onClose: () => void;
}) {
    const { log, toEnd } = useStickToEnd(replies);
    return (
        <aside aria-label="Thread" className="flex w-full min-w-0 flex-col md:w-80 md:shrink-0 md:border-l lg:w-96">
            <header className="flex h-14 shrink-0 items-center gap-2 border-b px-3">
                <Button variant="ghost" size="icon-lg" className="md:hidden" aria-label="Voltar" onClick={onClose}>
                    <ArrowLeft />
                </Button>
                <h2 className="flex-1 font-semibold">Thread</h2>
                <Button
                    variant="ghost"
                    size="icon-lg"
                    className="max-md:hidden"
                    aria-label="Fechar thread"
                    title="Fechar thread"
                    onClick={onClose}
                >
                    <X />
                </Button>
            </header>
            <div {...log} role="log" aria-label="Respostas" className="min-h-0 flex-1 overflow-y-auto pb-3">
                <Item place={place} m={root} replies={replies.length} />
                {replies.length > 0 && (
                    <p className="mx-4 mt-3 border-b pb-1 text-xs text-muted-foreground">{answers(replies.length)}</p>
                )}
                {replies.map((m, i) => (
                    <Item key={m.id} place={place} m={m} before={replies[i - 1] ?? root} />
                ))}
            </div>
            {error && <LoadError className="md:hidden" error={error} onRetry={onRetry} />}
            {!place.archived && (
                <Composer
                    autoFocus={!matchMedia('(pointer: coarse)').matches}
                    slug={place.slug}
                    conversation={conversation}
                    canAttach={!!place.can.attachments}
                    placeholder="Responder na thread"
                    onSend={async (...message) => {
                        await onSend(...message);
                        toEnd();
                    }}
                />
            )}
        </aside>
    );
}
