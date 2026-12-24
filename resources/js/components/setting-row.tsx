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
