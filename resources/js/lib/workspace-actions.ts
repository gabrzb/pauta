import { createContext, useContext } from 'react';
import { router } from '@inertiajs/react';
import { discard, enqueue, MESSAGE_PROPS, refused, resend } from '@/lib/realtime';
import type { Attachment, Message } from '@/types';

export interface WorkspaceActions {
    send: (
        convId: string,
        text: string,
        parentId?: string,
        attachments?: Attachment[],
        replyTo?: Message['replyTo'],
        keepDraft?: boolean,
    ) => void;
    retry: (id: string) => void;
    discard: (id: string) => void;
    edit: (id: string, text: string, onSuccess: () => void) => void;
    remove: (id: string) => void;
    togglePin: (id: string) => void;
    toggleSave: (id: string) => void;
    react: (id: string, emoji: string) => void;
    setDraft: (key: string, text: string) => void;
}

export const WorkspaceActionsContext = createContext<WorkspaceActions | null>(null);
export const useWorkspaceActions = () => useContext(WorkspaceActionsContext);

const quiet = { preserveScroll: true, preserveState: true } as const;
const only = (...props: string[]) => ({ ...quiet, async: true, only: [...props, 'items'] });
const PIN_PROPS = [...MESSAGE_PROPS, 'pinned'];
const draftTimers = new Map<string, ReturnType<typeof setTimeout>>();

export function serverActions(ws: string, me: string, messages: Message[], saved: string[]): WorkspaceActions {
    const message = (id: string) => `/w/${ws}/messages/${id}`;
    return {
        send: (convId, text, parentId, files, replyTo, keepDraft = false) => {
            // Sending drops the draft on the server: a save still waiting would bring it back.
            if (!keepDraft) clearTimeout(draftTimers.get(parentId ? `thread:${parentId}` : convId));
            const clientId = crypto.randomUUID();
            enqueue(
                ws,
                {
                    id: `local:${clientId}`,
                    convId,
                    userId: me,
                    parentId,
                    replyTo,
                    ts: new Date().toISOString(),
                    text,
                    reactions: [],
                    attachments: files,
                },
                `/w/${ws}/c/${convId}/messages`,
                {
                    body: text,
                    parent_id: parentId ? Number(parentId) : null,
                    reply_to_id: replyTo ? Number(replyTo.id) : null,
                    client_id: clientId,
                    keep_draft: keepDraft,
                    attachment_ids: (files ?? []).map((f) => Number(f.id)),
                },
            );
        },
        retry: resend,
        discard,
        edit: (id, text, onSuccess) =>
            router.patch(
                message(id),
                { body: text },
                { ...only(...PIN_PROPS, 'conversations', 'dms'), ...refused, onSuccess },
            ),
        remove: (id) => router.delete(message(id), quiet),
        togglePin: (id) =>
            messages.find((m) => m.id === id)?.pinned
                ? router.delete(`${message(id)}/pin`, only(...PIN_PROPS))
                : router.post(`${message(id)}/pin`, {}, only(...PIN_PROPS)),
        toggleSave: (id) =>
            saved.includes(id)
                ? router.delete(`${message(id)}/save`, only('saved'))
                : router.post(`${message(id)}/save`, {}, only('saved')),
        react: (id, emoji) =>
            messages.find((m) => m.id === id)?.reactions.some((r) => r.emoji === emoji && r.users.includes(me))
                ? router.delete(`${message(id)}/reactions`, { ...only(...MESSAGE_PROPS), data: { emoji } })
                : router.post(`${message(id)}/reactions`, { emoji }, only(...MESSAGE_PROPS)),
        setDraft: (key, text) => {
            const parent = key.startsWith('thread:') ? key.slice('thread:'.length) : null;
            const convId = parent ? messages.find((m) => m.id === parent)?.convId : key;
            if (!convId) return;
            clearTimeout(draftTimers.get(key));
            draftTimers.set(
                key,
                setTimeout(
                    () =>
                        router.post(
                            `/w/${ws}/drafts`,
                            { conversation_id: Number(convId), parent_id: parent ? Number(parent) : null, body: text },
                            { ...quiet, only: ['drafts'], async: true },
                        ),
                    800,
                ),
            );
        },
    };
}
