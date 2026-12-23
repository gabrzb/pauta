import { useEffect, useRef, useState } from 'react';
import { Download, FileSpreadsheet, FileText, Image, Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { formatSize } from '@/lib/uploads';
import { useAction } from './form';
import { Server, type Attachment } from './mygo';

const icons: Record<string, typeof FileText> = { imagem: Image, planilha: FileSpreadsheet };

export function AttachmentView({ slug, a }: { slug: string; a: Attachment }) {
    const { busy, error, run } = useAction();
    const [broken, setBroken] = useState(false);
    const Icon = icons[a.kind] ?? FileText;
    const open = () => void run(() => Server.openFile(slug, a.id, a.name));
    return (
        <div className="mt-1.5 max-w-sm">
            {a.kind === 'imagem' && !broken && (
                <button
                    type="button"
                    aria-label={`Abrir ${a.name}`}
                    disabled={busy}
                    className="block h-48 w-full overflow-hidden rounded-lg border bg-muted outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    onClick={open}
                >
                    <Thumbnail slug={slug} a={a} onBroken={() => setBroken(true)} />
                </button>
            )}
            <div className="flex items-center gap-1">
                <button
                    type="button"
                    disabled={busy}
                    className="flex min-h-10 min-w-0 flex-1 items-center gap-2 rounded-md px-1 text-left outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
                    onClick={open}
                >
                    {busy ? <Loader2 className="size-4 shrink-0 animate-spin" /> : <Icon className="size-4 shrink-0" />}
                    <span className="truncate">{a.name}</span>
                    <span className="shrink-0 text-xs text-muted-foreground">{formatSize(a.size)}</span>
                </button>
                <Button
                    variant="ghost"
                    size="icon-lg"
                    aria-label={`Salvar ${a.name}`}
                    title="Salvar uma cópia"
                    disabled={busy}
                    onClick={() => void run(() => Server.saveFile(slug, a.id, a.name))}
                >
                    <Download />
                </Button>
            </div>
            {error && (
                <p role="alert" className="text-sm text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}

/** Its address lasts a few minutes, so it is asked for when the image is about to show. */
function Thumbnail({ slug, a, onBroken }: { slug: string; a: Attachment; onBroken: () => void }) {
    const [src, setSrc] = useState<string>();
    const box = useRef<HTMLSpanElement>(null);
    const broken = useRef(onBroken);
    useEffect(() => {
        const seen = new IntersectionObserver(
            (entries) => {
                if (!entries.some((e) => e.isIntersecting)) return;
                seen.disconnect();
                Server.fileURL(slug, a.id).then(setSrc, () => broken.current());
            },
            { rootMargin: '200px' },
        );
        seen.observe(box.current!);
        return () => seen.disconnect();
    }, [slug, a.id]);
    return (
        <span ref={box} className="block size-full">
            {src && <img src={src} alt="" className="size-full object-contain" onError={onBroken} />}
        </span>
    );
}
