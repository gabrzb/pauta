import { useState, type ReactElement, type ReactNode } from 'react';
import { router, usePage } from '@inertiajs/react';
import { Search } from 'lucide-react';
import { Avatar } from '@/components/chat';
import { RowsSkeleton } from '@/components/loading';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { openDm, useWorkspace } from '@/lib/workspace';
import type { User, WorkspaceProps } from '@/types';

/** A dialog to pick people among those this person may find, opened by trigger with children inside it. */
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
                    <div className="relative">
                        <Search className="absolute top-2 left-2.5 size-4 text-muted-foreground" />
                        <Input
                            autoFocus
                            aria-label="Buscar pessoas"
                            placeholder="Nome ou cargo"
                            className="pl-8"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                        />
                    </div>
                    <ul className="h-64 overflow-y-auto rounded-md border">
                        {list.map((u) => {
                            const on = picked.includes(u.id);
                            return (
                                <li key={u.id}>
                                    <label className="flex cursor-pointer items-center gap-2.5 border-b px-3 py-2 hover:bg-accent/50 has-data-disabled:opacity-50">
                                        <Checkbox
                                            checked={on}
                                            disabled={!on && picked.length >= max}
                                            onCheckedChange={(v) =>
                                                setPicked(v ? [...picked, u.id] : picked.filter((id) => id !== u.id))
                                            }
                                        />
                                        <Avatar user={u} size={26} />
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate font-semibold">{u.name}</span>
                                            <span className="block truncate text-xs text-muted-foreground">
                                                {u.title}
                                            </span>
                                        </span>
                                    </label>
                                </li>
                            );
                        })}
                        {!findable && (
                            <li>
                                <RowsSkeleton />
                            </li>
                        )}
                        {findable && !list.length && (
                            <li className="p-4 text-center text-muted-foreground">
                                {people.length ? `Ninguém com “${q}” no nome ou cargo.` : 'Ninguém para adicionar.'}
                            </li>
                        )}
                    </ul>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                            Cancelar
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

/** Starts a DM, or a group one when several people are picked. */
export function NewMessage({ trigger, children }: { trigger: ReactElement; children: ReactNode }) {
    const { ws } = useWorkspace();
    return (
        <PeoplePicker
            trigger={trigger}
            title="Nova mensagem"
            description="Escolha uma pessoa, ou até 8 para uma conversa em grupo."
            submitLabel={(n) => (n > 1 ? 'Abrir conversa em grupo' : 'Abrir conversa')}
            max={8}
            onSubmit={(ids) => openDm(ws, ...ids)}
        >
            {children}
        </PeoplePicker>
    );
}
