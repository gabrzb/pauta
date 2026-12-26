import { useState } from 'react';
import { Dialog as DialogPrimitive } from '@base-ui/react/dialog';
import { Download, FileSpreadsheet, FileText, Image, Reply, Share, X, ZoomIn, ZoomOut } from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { setReplying } from '@/components/reply';
import { Button } from '@/components/ui/button';
import { BackCloses } from '@/lib/back';
import { copy } from '@/lib/clipboard';
import { when } from '@/lib/dates';
import { inApp, inPhoneApp, newTab } from '@/lib/platform';
import { formatSize } from '@/lib/uploads';
import { cn } from '@/lib/utils';
import { convLabel, messagePath, useWorkspace } from '@/lib/workspace';
import type { Attachment, Message } from '@/types';
import { t } from '@/lang';

export const fileIcon = { pdf: FileText, image: Image, spreadsheet: FileSpreadsheet, text: FileText };
type Sent = Pick<Message, 'userId' | 'convId' | 'ts'>;

export function ImageViewer({ a, by, m, onClose }: { a: Attachment; by: Sent; m?: Message; onClose: () => void }) {
    const s = useWorkspace();
    const [zoom, setZoom] = useState(1);
    const author = s.user(by.userId);
    const conv = s.conv(by.convId);
    const where = conv ? convLabel(conv) : '';
    const src = `/w/${s.ws}/files/${a.id}`;
    const share = (m: Message) => {
        const url = `${location.origin}${messagePath(s.ws, m)}`;
        if (navigator.share) navigator.share({ title: a.name, url }).catch(() => {});
        else copy(url, t.common.linkCopied);
    };
    const tool =
        'flex h-10 items-center gap-2 rounded-lg bg-white/10 px-3 text-sm font-semibold text-white outline-none hover:bg-white/20 focus-visible:ring-2 focus-visible:ring-white/70';
    const replyAndShare = (
        <>
            {m && !m.parentId && (
                <button className={tool} onClick={() => (onClose(), setReplying(m))}>
                    <Reply className="size-4" />
                    {t.chat.reply}
                </button>
            )}
            {inPhoneApp() ? (
                <a href={`${src}#share`} {...newTab} className={tool}>
                    <Share className="size-4" />
                    {t.files.share}
                </a>
            ) : (
                m && (
                    <button className={tool} onClick={() => share(m)}>
                        <Share className="size-4" />
                        {t.files.share}
                    </button>
                )
            )}
        </>
    );
    return (
        <DialogPrimitive.Root open onOpenChange={(o) => !o && onClose()}>
            <DialogPrimitive.Portal>
                <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-stone-950/90" />
                <DialogPrimitive.Popup className="fixed inset-0 z-50 flex flex-col text-white outline-none">
                    <BackCloses />
                    <DialogPrimitive.Title className="sr-only">{a.name}</DialogPrimitive.Title>
                    <header className="flex items-center gap-3 p-4">
                        <DialogPrimitive.Close
                            aria-label={t.common.close}
                            className={cn(tool, 'w-10 justify-center px-0 md:hidden')}
                        >
                            <X className="size-5" />
                        </DialogPrimitive.Close>
                        <Avatar user={author} size={40} />
                        <div className="min-w-0 flex-1">
                            <p className="truncate font-bold">{author.name}</p>
                            <p className="truncate text-xs text-white/70">
                                <span className="hidden md:inline">{t.chat.in} </span>
                                {where} · {when(by.ts)}
                                <span className="hidden md:inline">
                                    {' '}
                                    · {a.name} · {formatSize(a.size)}
                                </span>
                            </p>
                        </div>
                        <div className="hidden items-center gap-2 md:flex">
                            <button
                                aria-label={t.files.zoomOut}
                                className={cn(tool, 'w-10 justify-center px-0')}
                                onClick={() => setZoom((z) => Math.max(0.5, z - 0.25))}
                            >
                                <ZoomOut className="size-5" />
                            </button>
                            <button
                                aria-label={t.files.zoomIn}
                                className={cn(tool, 'w-10 justify-center px-0')}
                                onClick={() => setZoom((z) => Math.min(3, z + 0.25))}
                            >
                                <ZoomIn className="size-5" />
                            </button>
                            {replyAndShare}
                        </div>
                        <a
                            href={src}
                            download={inApp() ? undefined : a.name}
                            className={cn(tool, 'max-md:w-10 max-md:justify-center max-md:px-0')}
                        >
                            <Download className="size-4" />
                            <span className="max-md:sr-only">{t.files.download}</span>
                        </a>
                        <DialogPrimitive.Close
                            aria-label={t.common.close}
                            className={cn(tool, 'hidden w-10 justify-center px-0 md:flex')}
                        >
                            <X className="size-5" />
                        </DialogPrimitive.Close>
                    </header>
                    <div
                        className="flex min-h-0 flex-1 items-center justify-center overflow-auto p-2 md:px-16"
                        onClick={(e) => e.target === e.currentTarget && onClose()}
                    >
                        <img
                            src={src}
                            alt={a.name}
                            className="max-h-full max-w-full rounded-md object-contain transition-transform"
                            style={{ transform: `scale(${zoom})` }}
                        />
                    </div>
                    <footer className="flex flex-col items-center gap-3 p-4 text-sm text-white/80">
                        {t.files.zoomed(Math.round(zoom * 100))}
                        <div className="flex gap-3 md:hidden">{replyAndShare}</div>
                    </footer>
                </DialogPrimitive.Popup>
            </DialogPrimitive.Portal>
        </DialogPrimitive.Root>
    );
}

export function AttachmentCard({ a, by, m, sending }: { a: Attachment; by: Sent; m?: Message; sending?: boolean }) {
    const { ws } = useWorkspace();
    const [open, setOpen] = useState(false);
    const [loaded, setLoaded] = useState(false);
    const Icon = fileIcon[a.kind];
    if (a.kind === 'image' && !sending)
        return (
            <figure className="mt-1.5 w-fit max-w-full sm:max-w-md">
                {open && <ImageViewer a={a} by={by} m={m} onClose={() => setOpen(false)} />}
                <a
                    href={`/w/${ws}/files/${a.id}`}
                    {...newTab}
                    aria-label={t.files.openNamed(a.name)}
                    onClick={(e) => (e.preventDefault(), setOpen(true))}
                >
                    <img
                        src={`/w/${ws}/files/${a.id}`}
                        alt={a.name}
                        loading="lazy"
                        onLoad={() => setLoaded(true)}
                        onError={() => setLoaded(true)}
                        className={cn(
                            'max-h-80 max-w-full rounded-lg border bg-muted object-contain',
                            !loaded && 'h-48 w-72 animate-pulse bg-accent text-transparent',
                        )}
                    />
                </a>
                <figcaption className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                    <Image className="size-3.5" />
                    {a.name} · {formatSize(a.size)}
                </figcaption>
            </figure>
        );
    return (
        <div className="mt-1.5 flex w-full max-w-sm items-center gap-3 rounded-lg border bg-card p-2.5">
            <span className="flex size-9 items-center justify-center rounded-md bg-muted">
                <Icon className="size-4" />
            </span>
            <span className="min-w-0 flex-1">
                <span className="block truncate font-semibold">{a.name}</span>
                <span className="text-xs text-muted-foreground">
                    {a.kind.toUpperCase()} · {formatSize(a.size)}
                </span>
            </span>
            {!sending && inPhoneApp() && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={t.files.shareNamed(a.name)}
                    render={<a href={`/w/${ws}/files/${a.id}#share`} {...newTab} />}
                >
                    <Share />
                </Button>
            )}
            {!sending && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={t.files.downloadNamed(a.name)}
                    render={<a href={`/w/${ws}/files/${a.id}`} {...newTab} />}
                >
                    <Download />
                </Button>
            )}
        </div>
    );
}
