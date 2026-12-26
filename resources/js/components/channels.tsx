import { useState, type ReactElement, type ReactNode } from 'react';
import { useForm } from '@inertiajs/react';
import { Hash, Lock } from 'lucide-react';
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
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { cn } from '@/lib/utils';
import { isChannelName, useWorkspace } from '@/lib/workspace';
import { t } from '@/lang';

export function CreateChannel({ trigger, children }: { trigger: ReactElement; children: ReactNode }) {
    const s = useWorkspace();
    const [open, setOpen] = useState(false);
    const form = useForm({ name: '', description: '', private: false });
    const { name } = form.data;
    const taken = [...s.convs, ...s.others].some((c) => c.kind === 'channel' && c.name === name);
    const valid = isChannelName(name) && !taken;
    const error = form.errors.name ?? (taken ? t.channels.nameTaken : undefined);
    return (
        <Dialog
            open={open}
            onOpenChange={(v) => {
                setOpen(v);
                if (!v) form.reset();
            }}
        >
            <DialogTrigger render={trigger}>{children}</DialogTrigger>
            <DialogContent className="sm:max-w-md">
                <form
                    className="space-y-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        if (valid) form.post(`/w/${s.ws}/channels`, { onSuccess: () => setOpen(false) });
                    }}
                >
                    <DialogHeader>
                        <DialogTitle>{t.common.createChannel}</DialogTitle>
                        <DialogDescription>{t.channels.createDesc}</DialogDescription>
                    </DialogHeader>
                    <div className="space-y-1.5">
                        <Label htmlFor="cn">{t.common.name}</Label>
                        <div className="relative">
                            <Hash className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                            <Input
                                id="cn"
                                autoFocus
                                className="pl-8"
                                placeholder={t.channels.nameExample}
                                value={name}
                                onChange={(e) => form.setData('name', e.target.value.toLowerCase().replace(/\s/g, '-'))}
                                aria-invalid={!!name && (!valid || !!error)}
                            />
                        </div>
                        <p
                            className={cn(
                                'text-xs',
                                name && (!valid || error) ? 'text-destructive' : 'text-muted-foreground',
                            )}
                        >
                            {error ?? t.channels.nameHelp}
                        </p>
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="cd">
                            {t.common.description}{' '}
                            <span className="font-normal text-muted-foreground">{t.channels.optional}</span>
                        </Label>
                        <Textarea
                            id="cd"
                            value={form.data.description}
                            onChange={(e) => form.setData('description', e.target.value)}
                        />
                    </div>
                    <label className="flex items-center justify-between gap-4">
                        <span>
                            <span className="flex items-center gap-1.5 font-semibold">
                                <Lock className="size-3.5" />
                                {t.channels.private}
                            </span>
                            <span className="text-xs text-muted-foreground">{t.channels.privateHelp}</span>
                        </span>
                        <Switch checked={form.data.private} onCheckedChange={(v) => form.setData('private', v)} />
                    </label>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                            {t.common.cancel}
                        </Button>
                        <Button type="submit" disabled={!valid || form.processing}>
                            {t.common.create}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
