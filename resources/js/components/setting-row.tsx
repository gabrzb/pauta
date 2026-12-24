import type { ReactNode } from 'react';

export function Row({ title, desc, children }: { title: string; desc?: ReactNode; children: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-x-6 gap-y-2.5 border-b py-3.5 max-md:flex-wrap">
            <div className="max-md:flex-1 max-md:basis-40">
                <p className="font-semibold">{title}</p>
                {desc && <p className="text-xs text-muted-foreground">{desc}</p>}
            </div>
            {children}
        </div>
    );
}

export function Section({ title, desc, children }: { title: string; desc?: string; children: ReactNode }) {
    return (
        <section className="grid gap-4 border-t py-6 md:grid-cols-[240px_minmax(0,28rem)] md:gap-10">
            <div className="space-y-1">
                <h2 className="font-semibold">{title}</h2>
                {desc && <p className="text-xs leading-relaxed text-muted-foreground">{desc}</p>}
            </div>
            <div className="space-y-4">{children}</div>
        </section>
    );
}
