import { Fragment, type ReactNode } from 'react';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';
import type { User } from '@/types';
import { newTab } from '@/lib/platform';

export const plain = (text: string) =>
    text
        .replace(/```\n?([\s\S]*?)\n?```|`([^`]+)`|\*\*([^*]+)\*\*|_([^_]+)_|~([^~]+)~/g, (_, ...found) =>
            found.slice(0, 5).find((inner) => inner !== undefined),
        )
        .trim();

const escaped = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// Longest names first, as on the server: "@Ana Paula" doesn't call "Ana".
function mentionPattern(users: User[], handles: string[]) {
    const names = users
        .map((u) => u.name)
        .filter(Boolean)
        .sort((a, b) => b.length - a.length)
        .map((name) => `${escaped(name)}(?![\\p{L}\\p{Nd}])`);
    return `@(?:${[...names, `(?:${['canal', 'channel', ...handles].join('|')})(?![a-z0-9-])`].join('|')})`;
}

type Workspace = Pick<ReturnType<typeof useWorkspace>, 'members' | 'groupHandles'>;

let compiled: (Workspace & { mention: RegExp; markup: RegExp }) | undefined;

/** Compiled once for each change of the people or the groups, not for each message. */
export function patterns({ members, groupHandles }: Workspace) {
    if (compiled?.members !== members || compiled.groupHandles !== groupHandles) {
        const mention = mentionPattern(
            members,
            groupHandles.map((g) => g.handle),
        );
        compiled = {
            members,
            groupHandles,
            mention: new RegExp(mention, 'gu'),
            markup: new RegExp(`(\\*\\*[^*]+\\*\\*|_[^_]+_|~[^~]+~|\`[^\`]+\`|${mention}|https?://\\S+)`, 'gu'),
        };
    }
    return compiled;
}

function inline(text: string, markup: RegExp, meName: string): ReactNode[] {
    return text.split(markup).map((p, i) => {
        if (!p) return null;
        if (p.startsWith('**')) return <strong key={i}>{p.slice(2, -2)}</strong>;
        if (p.startsWith('_') && p.length > 2) return <em key={i}>{p.slice(1, -1)}</em>;
        if (p.startsWith('~') && p.length > 2) return <s key={i}>{p.slice(1, -1)}</s>;
        if (p.startsWith('`'))
            return (
                <code key={i} className="rounded bg-muted px-1 py-0.5 font-mono text-[0.85em] text-mention-foreground">
                    {p.slice(1, -1)}
                </code>
            );
        if (p.startsWith('@')) {
            const mine = p === `@${meName}` || p === '@canal' || p === '@channel';
            return (
                <span
                    key={i}
                    className={cn('rounded px-0.5 font-semibold text-mention-foreground', mine ? 'bg-mention' : '')}
                >
                    {p}
                </span>
            );
        }
        if (p.startsWith('http'))
            return (
                <a
                    key={i}
                    href={p}
                    {...newTab}
                    className="text-primary underline underline-offset-2 hover:no-underline"
                >
                    {p.replace(/^https?:\/\//, '')}
                </a>
            );
        return <Fragment key={i}>{p}</Fragment>;
    });
}

export function RichText({ text }: { text: string }) {
    const s = useWorkspace();
    const { markup } = patterns(s);
    return (
        <div className="text-[0.9375rem] leading-relaxed break-words whitespace-pre-wrap">
            {text.split(/```\n?([\s\S]*?)\n?```/).map((part, i) =>
                i % 2 ? (
                    <pre
                        key={i}
                        className="my-1 overflow-x-auto rounded-md border bg-muted px-3 py-2 font-mono text-[0.8rem] leading-6"
                    >
                        {part}
                    </pre>
                ) : (
                    <Fragment key={i}>{inline(part, markup, s.me.name)}</Fragment>
                ),
            )}
        </div>
    );
}
