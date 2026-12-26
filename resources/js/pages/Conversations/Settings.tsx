import { Link, router, useForm } from '@inertiajs/react';
import { ArrowLeft, LogOut, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { isChannelName, useWorkspace } from '@/lib/workspace';
import type { Conversation } from '@/types';
import { t } from '@/lang';

export default function Settings({ conversation: c }: { conversation: Conversation }) {
    const s = useWorkspace();
    const base = `/w/${s.ws}/c/${c.id}`;
    const form = useForm({ name: c.name, topic: c.topic ?? '', description: c.description ?? '' });
    const valid = isChannelName(form.data.name);
    const nameError = form.errors.name ?? (valid ? undefined : t.channels.nameRule);
    return (
        <>
            <header className="flex h-13 max-md:h-14 shrink-0 items-center gap-2 border-b px-2 md:px-4">
                <Button variant="ghost" size="icon-sm" aria-label={t.channels.back} render={<Link href={base} />}>
                    <ArrowLeft />
                </Button>
                <h1 className="font-bold">{t.channels.configure(c.name)}</h1>
            </header>
            <form
                className="max-w-xl flex-1 space-y-5 overflow-y-auto p-4 md:p-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    if (valid) form.put(base, { preserveScroll: true });
                }}
            >
                <div className="space-y-1.5">
                    <Label htmlFor="name">{t.common.name}</Label>
                    <Input
                        id="name"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value.toLowerCase().replace(/\s/g, '-'))}
                        aria-invalid={!!nameError}
                        aria-describedby="name-help"
                    />
                    <p
                        id="name-help"
                        className={nameError ? 'text-xs text-destructive' : 'text-xs text-muted-foreground'}
                    >
                        {nameError ?? t.channels.nameRule}
                    </p>
                </div>
                <div className="space-y-1.5">
                    <Label htmlFor="topic">{t.channels.topic}</Label>
                    <Input id="topic" value={form.data.topic} onChange={(e) => form.setData('topic', e.target.value)} />
                </div>
                <div className="space-y-1.5">
                    <Label htmlFor="desc">{t.common.description}</Label>
                    <Textarea
                        id="desc"
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                    />
                </div>
                <label className="flex items-center justify-between gap-4 rounded-lg border p-3">
                    <span>
                        <span className="block font-semibold">{t.channels.mute}</span>
                        <span className="text-xs text-muted-foreground">{t.channels.muteHelp}</span>
                    </span>
                    <Switch
                        checked={!!c.muted}
                        onCheckedChange={(v) =>
                            v
                                ? router.post(`${base}/mute`, {}, { preserveScroll: true })
                                : router.delete(`${base}/mute`, { preserveScroll: true })
                        }
                    />
                </label>
                <Button type="submit" disabled={form.processing}>
                    {t.common.saveChanges}
                </Button>
                <div className="space-y-3 border-t pt-5">
                    <h2 className="font-semibold">{t.channels.leaveOrArchive}</h2>
                    <div className="flex flex-wrap gap-2">
                        <AlertDialog>
                            <AlertDialogTrigger render={<Button variant="destructive" type="button" />}>
                                <LogOut />
                                {t.channels.leave}
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                                <AlertDialogHeader>
                                    <AlertDialogTitle>{t.channels.leaveAsk(c.name)}</AlertDialogTitle>
                                    <AlertDialogDescription>
                                        {c.private ? t.channels.leavePrivate : t.channels.leavePublic}
                                    </AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                                    <AlertDialogAction
                                        variant="destructive"
                                        onClick={() => router.delete(`${base}/members`)}
                                    >
                                        <LogOut />
                                        {t.channels.leaveNow}
                                    </AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                        <AlertDialog>
                            <AlertDialogTrigger
                                render={
                                    <Button
                                        variant="destructive"
                                        type="button"
                                        disabled={c.createdBy !== s.me.id && !s.isAdmin}
                                    />
                                }
                            >
                                <Trash2 />
                                {t.channels.archive}
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                                <AlertDialogHeader>
                                    <AlertDialogTitle>{t.channels.archiveAsk(c.name)}</AlertDialogTitle>
                                    <AlertDialogDescription>{t.channels.archiveDesc}</AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                                    <AlertDialogAction
                                        variant="destructive"
                                        onClick={() => router.post(`${base}/archive`)}
                                    >
                                        <Trash2 />
                                        {t.channels.archiveNow}
                                    </AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                    </div>
                </div>
            </form>
        </>
    );
}
