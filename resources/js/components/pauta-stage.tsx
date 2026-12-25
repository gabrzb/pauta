import { useEffect, useState, type ReactNode } from 'react';
import art from '../../images/pauta-p.webp';
import { Auta } from '@/components/wordmark';
import { lastWorkspace } from '@/lib/workspace';

function Seal({ name, initials }: { name: string; initials: string }) {
    const label = `${name.toUpperCase().slice(0, 55)} • `;
    const ring = label.repeat(Math.max(1, Math.floor(58 / label.length))).replaceAll(' ', '\u00a0');
    return (
        <svg
            viewBox="0 0 190 190"
            role="img"
            aria-label={name}
            className="absolute top-0 right-0 size-28 max-[22.4rem]:size-20 rotate-8 rounded-full bg-white shadow-[0_10px_28px_#7F1D1D40] lg:top-auto lg:right-auto lg:bottom-[calc(10*var(--u))] lg:left-[calc(212*var(--u))] lg:size-[calc(190*var(--u))]"
        >
            <path id="seal-ring" d="M95 31a64 64 0 1 1-.01 0" fill="none" />
            <text className="font-mono text-[11px]" fill="#0F2A4A">
                <textPath href="#seal-ring" textLength={400}>
                    {ring}
                </textPath>
            </text>
            <circle cx="95" cy="95" r="40" fill="#0F2A4A" />
            <text
                x="95"
                y="95"
                textAnchor="middle"
                dominantBaseline="central"
                className="text-[30px] font-bold"
                fill="#fff"
            >
                {initials}
            </text>
        </svg>
    );
}

/**
 * The login page inside Pauta's P. Sizes are the design's (1440x900) times --u; from lg up --u
 * follows the window, and below it the P is only the logo above the form.
 */
export function PautaStage({ title, children, footer }: { title: string; children: ReactNode; footer: ReactNode }) {
    const [company, setCompany] = useState<ReturnType<typeof lastWorkspace.get>>(null);
    useEffect(() => setCompany(lastWorkspace.get()), []);
    return (
        <main className="flex min-h-dvh justify-center overflow-hidden bg-card p-6 [--u:0.16px] lg:min-h-[max(100dvh,760px)] lg:p-0 lg:[--u:clamp(0.86px,min(100vw/1440,100dvh/900),1.25px)]">
            <div className="relative my-auto w-full max-w-sm space-y-6 lg:h-[calc(828.3*var(--u))] lg:w-[calc(1164*var(--u))] lg:max-w-none lg:space-y-0">
                <h1 className="sr-only">{title}</h1>
                <div className="relative h-[calc(828.3*var(--u))] lg:static lg:h-auto">
                    <img
                        src={art}
                        alt="Pauta"
                        width={1215}
                        height={1656}
                        className="absolute top-0 left-0 h-[calc(828.3*var(--u))] w-[calc(607.2*var(--u))] max-w-none"
                    />
                    <Auta className="absolute top-[calc(419*var(--u))] left-[calc(634*var(--u))] w-[calc(530*var(--u))] fill-[#C8143F] dark:fill-primary" />
                    {company && <Seal {...company} />}
                </div>
                <div className="lg:absolute lg:top-[calc(83*var(--u))] lg:left-[calc(146*var(--u))] lg:flex lg:h-[calc(400*var(--u))] lg:w-[calc(300*var(--u))] lg:flex-col lg:justify-center lg:[&_form]:space-y-2 lg:[&_label]:text-[13px]">
                    {children}
                </div>
                <div className="space-y-1.5 text-muted-foreground lg:absolute lg:top-[calc(690*var(--u))] lg:left-[calc(440*var(--u))]">
                    {footer}
                </div>
            </div>
        </main>
    );
}
