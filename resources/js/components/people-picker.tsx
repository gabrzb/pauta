import { useState, type ReactElement, type ReactNode } from 'react';
import { router, usePage } from '@inertiajs/react';
import { RowsSkeleton } from '@/components/loading';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { openDm, useWorkspace } from '@/lib/workspace';
import type { User, WorkspaceProps } from '@/types';
import { SearchInput } from '@/components/search-input';
import { PersonOption } from '@/components/person-option';
import { t } from '@/lang';

export function PeoplePicker({
    trigger,
    children,
    title,
    description,
    submitLabel,
    max = 100,
    allow = () => true,
    onSubmit,
}: {
    trigger: ReactElement;
    children: ReactNode;
    title: string;
    description: string;
    submitLabel: (picked: number) => string;
    max?: number;
    allow?: (u: User) => boolean;
    onSubmit: (ids: string[]) => void;
}) {
    const { me } = useWorkspace();
    const { findable } = usePage<WorkspaceProps>().props;
    const [open, setOpen] = useState(false);
    const [q, setQ] = useState('');
    const [picked, setPicked] = useState<string[]>([]);
    const people = (findable ?? []).filter((u) => u.id !== me.id && allow(u));
    const list = people.filter((u) => `${u.name} ${u.title}`.toLowerCase().includes(q.trim().toLowerCase()));
    return (
        <Dialog
            open={open}
            onOpenChange={(v) => {
                setOpen(v);
                setQ('');
                setPicked([]);
                if (v) router.reload({ only: ['findable'] });
            }}
        >
            <DialogTrigger render={trigger}>{children}</DialogTrigger>
            <DialogContent className="sm:max-w-md">
                <form
                    className="min-w-0 space-y-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        if (!picked.length) return;
                        setOpen(false);
                        onSubmit(picked);
                    }}
                >
                    <DialogHeader>
                        <DialogTitle>{title}</DialogTitle>
                        <DialogDescription>{description}</DialogDescription>
                    </DialogHeader>
                    <SearchInput
                        autoFocus
                        label={t.common.searchPeople}
                        placeholder={t.common.nameOrTitle}
                        value={q}
                        onChange={setQ}
                    />
                    <ul className="h-64 overflow-y-auto rounded-md border">
                        {list.map((u) => {
                            const on = picked.includes(u.id);
                            return (
                                <PersonOption
                                    key={u.id}
                                    user={u}
                                    sub={u.title}
                                    checked={on}
                                    disabled={!on && picked.length >= max}
                                    onCheckedChange={(v) =>
                                        setPicked(v ? [...picked, u.id] : picked.filter((id) => id !== u.id))
                                    }
                                />
                            );
                        })}
                        {!findable && (
                            <li>
                                <RowsSkeleton />
                            </li>
                        )}
                        {findable && !list.length && (
                            <li className="p-4 text-center text-muted-foreground">
                                {t.people.nobodyToAdd(people.length ? q : '')}
                            </li>
                        )}
                    </ul>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                            {t.common.cancel}
                        </Button>
                        <Button type="submit" disabled={!picked.length}>
                            {submitLabel(picked.length)}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function NewMessage({ trigger, children }: { trigger: ReactElement; children: ReactNode }) {
    const { ws } = useWorkspace();
    return (
        <PeoplePicker
            trigger={trigger}
            title={t.common.newMessage}
            description={t.people.dmDesc}
            submitLabel={(n) => (n > 1 ? t.people.openGroupDm : t.people.openDm)}
            max={8}
            onSubmit={(ids) => openDm(ws, ...ids)}
        >
            {children}
        </PeoplePicker>
    );
}
