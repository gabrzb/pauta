import { useEffect, useMemo, useRef, useState, type ReactElement, type ReactNode } from 'react';
import { Popover } from '@base-ui/react/popover';
import { Apple, Car, Clock, Flag, Hash, Lightbulb, PawPrint, Search, Smile, Trophy, Users } from 'lucide-react';
import { BackCloses } from '@/lib/back';
import { cn, isPhone } from '@/lib/utils';
import { locale, t } from '@/lang';

interface Emoji {
    unicode: string;
    label: string;
    group?: number;
    order?: number;
    tags?: string[];
}

const GROUPS = [
    { id: 0, label: t.chat.emojiGroups.smileys, icon: Smile },
    { id: 1, label: t.chat.emojiGroups.people, icon: Users },
    { id: 3, label: t.chat.emojiGroups.animals, icon: PawPrint },
    { id: 4, label: t.chat.emojiGroups.food, icon: Apple },
    { id: 5, label: t.chat.emojiGroups.travel, icon: Car },
    { id: 6, label: t.chat.emojiGroups.activities, icon: Trophy },
    { id: 7, label: t.chat.emojiGroups.objects, icon: Lightbulb },
    { id: 8, label: t.chat.emojiGroups.symbols, icon: Hash },
    { id: 9, label: t.chat.emojiGroups.flags, icon: Flag },
];

const RECENT_KEY = 'pauta:recent-emojis';
const OLD_RECENT_KEY = 'pauta:emojis-recentes';
const STARTERS = ['👍', '✅', '👀', '🙌', '😂', '🚀', '❤️', '🎉'];

export const recent = (): string[] => {
    try {
        return JSON.parse(localStorage.getItem(RECENT_KEY) ?? localStorage.getItem(OLD_RECENT_KEY) ?? '') as string[];
    } catch {
        return STARTERS;
    }
};
const remember = (e: string) =>
    localStorage.setItem(RECENT_KEY, JSON.stringify([e, ...recent().filter((x) => x !== e)].slice(0, 16)));

const DATA: Record<string, () => Promise<{ default: unknown }>> = {
    pt: () => import('emojibase-data/pt/compact.json'),
    en: () => import('emojibase-data/en/compact.json'),
    es: () => import('emojibase-data/es/compact.json'),
};

let loading: Promise<Emoji[]> | null = null;
const loadEmojis = () =>
    (loading ??= (DATA[locale.slice(0, 2)] ?? DATA.en)().then((m) =>
        (m.default as Emoji[]).filter((e) => e.group !== undefined && e.group !== 2),
    ));

const fold = (s: string) =>
    s
        .normalize('NFD')
        .replace(/\p{Diacritic}/gu, '')
        .toLowerCase();

export function EmojiPicker({
    trigger,
    children,
    onPick,
    onOpenChange,
}: {
    trigger: ReactElement;
    children: ReactNode;
    onPick: (emoji: string) => void;
    onOpenChange?: (open: boolean) => void;
}) {
    const [open, setOpen] = useState(false);
    const change = (o: boolean) => (setOpen(o), onOpenChange?.(o));
    return (
        <Popover.Root open={open} onOpenChange={change}>
            <Popover.Trigger render={trigger}>{children}</Popover.Trigger>
            <Popover.Portal>
                <Popover.Positioner side="top" align="end" sideOffset={6} collisionPadding={8} className="z-50">
                    <Popover.Popup className="w-[22rem] max-w-[calc(100vw-1rem)] rounded-xl border bg-popover text-popover-foreground shadow-lg outline-none">
                        {isPhone() && <BackCloses />}
                        {open && (
                            <Grid
                                onPick={(e) => {
                                    remember(e);
                                    onPick(e);
                                    change(false);
                                }}
                            />
                        )}
                    </Popover.Popup>
                </Popover.Positioner>
            </Popover.Portal>
        </Popover.Root>
    );
}

function Grid({ onPick }: { onPick: (emoji: string) => void }) {
    const [all, setAll] = useState<Emoji[] | null>(null);
    const [q, setQ] = useState('');
    const [hover, setHover] = useState<Emoji | null>(null);
    const body = useRef<HTMLDivElement>(null);
    useEffect(() => void loadEmojis().then(setAll), []);

    const found = useMemo(() => {
        const words = fold(q).split(/\s+/).filter(Boolean);
        if (!all || !words.length) return null;
        const hits = all.filter((e) => {
            const text = fold([e.label, ...(e.tags ?? [])].join(' '));
            return words.every((w) => text.includes(w));
        });
        const named = (e: Emoji) => words.every((w) => fold(e.label).includes(w));
        return [...hits.filter(named), ...hits.filter((e) => !named(e))];
    }, [all, q]);

    const groups = useMemo(
        () => GROUPS.map((g) => ({ ...g, list: all?.filter((e) => e.group === g.id) ?? [] })),
        [all],
    );
    const byUnicode = useMemo(() => new Map(all?.map((e) => [e.unicode, e])), [all]);
    const recents = recent().map((u) => byUnicode.get(u) ?? { unicode: u, label: u });

    const cell = (e: Emoji) => (
        <button
            key={e.unicode}
            type="button"
            title={e.label}
            aria-label={e.label}
            onMouseEnter={() => setHover(e)}
            onFocus={() => setHover(e)}
            onClick={() => onPick(e.unicode)}
            className="flex size-9 items-center justify-center rounded-md text-[1.35rem] outline-none hover:bg-accent focus-visible:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
        >
            {e.unicode}
        </button>
    );
    const section = (id: string, label: string, list: Emoji[]) => (
        <section key={id} id={id} aria-label={label}>
            <h3 className="sticky top-0 z-10 bg-popover/95 px-1 pt-2 pb-1 text-[11px] font-semibold text-muted-foreground uppercase">
                {label}
            </h3>
            <div className="grid grid-cols-8">{list.map(cell)}</div>
        </section>
    );

    return (
        <div className="flex flex-col">
            <div className="border-b p-2">
                <label className="relative block">
                    <span className="sr-only">{t.chat.searchEmoji}</span>
                    <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                    <input
                        autoFocus={!isPhone()}
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        onKeyDown={(e) => {
                            if (e.key === 'Enter' && found?.[0]) {
                                e.preventDefault();
                                onPick(found[0].unicode);
                            }
                        }}
                        placeholder={t.chat.searchEmoji}
                        className="h-8 w-full rounded-md border bg-background pr-2 pl-8 text-base outline-none focus-visible:ring-2 focus-visible:ring-ring max-md:h-10 md:text-sm"
                    />
                </label>
            </div>
            {!found && (
                <nav aria-label={t.chat.categories} className="flex justify-between border-b px-1.5 py-1">
                    {[{ id: -1, label: t.chat.recentEmojis, icon: Clock }, ...GROUPS].map((g) => (
                        <button
                            key={g.id}
                            type="button"
                            title={g.label}
                            aria-label={g.label}
                            onClick={() =>
                                body.current?.querySelector(`#emoji-group-${g.id}`)?.scrollIntoView({ block: 'start' })
                            }
                            className="flex size-8 items-center justify-center rounded-md text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
                        >
                            <g.icon className="size-4" />
                        </button>
                    ))}
                </nav>
            )}
            <div ref={body} className="h-72 overflow-y-auto px-1.5 pb-1.5">
                {!all ? (
                    <p className="p-4 text-center text-sm text-muted-foreground">{t.chat.loadingEmojis}</p>
                ) : found ? (
                    found.length ? (
                        section('emoji-results', t.chat.results(found.length), found)
                    ) : (
                        <p className="p-4 text-center text-sm text-muted-foreground">{t.chat.noEmoji(q)}</p>
                    )
                ) : (
                    <>
                        {section('emoji-group--1', t.chat.recentEmojis, recents)}
                        {groups.map((g) => section(`emoji-group-${g.id}`, g.label, g.list))}
                    </>
                )}
            </div>
            <p className={cn('flex h-9 items-center gap-2 border-t px-3 text-sm', !hover && 'text-muted-foreground')}>
                {hover ? (
                    <>
                        <span className="text-xl">{hover.unicode}</span>
                        <span className="truncate">{hover.label}</span>
                    </>
                ) : (
                    t.chat.pickEmoji
                )}
            </p>
        </div>
    );
}
