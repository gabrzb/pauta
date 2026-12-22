import type { ReactNode } from 'react';

/** One setting of the Preferências page: what it is on the left, its control on the right. */
export function Row({ title, desc, children }: { title: string; desc?: ReactNode; children: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-6 border-b py-3.5">
            <div>
                <p className="font-semibold">{title}</p>
                {desc && <p className="text-xs text-muted-foreground">{desc}</p>}
            </div>
            {children}
        </div>
    );
}
