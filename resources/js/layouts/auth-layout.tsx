import type { ComponentProps, ReactNode } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { CircleAlert } from 'lucide-react';
import BlurText from '@/components/BlurText';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { fast } from '@/components/chat';
import { usePlatform } from '@/lib/platform';
import { cn } from '@/lib/utils';

export function Logo({ className }: { className?: string }) {
    const { name, logo } = usePlatform();
    return (
        <span className={cn('flex min-w-0 items-center gap-2 text-lg font-bold', className)}>
            {logo ? (
                <img src={logo} alt={name} className="h-8 max-w-full object-contain object-left" />
            ) : (
                <>
                    <span
                        className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary text-[15px] font-extrabold text-primary-foreground"
                        aria-hidden
                    >
                        {name.charAt(0).toUpperCase()}
                    </span>
                    <span className="truncate">{name}</span>
                </>
            )}
        </span>
    );
}

export function AuthLayout({
    title,
    sub,
    children,
    aside = true,
}: {
    title: string;
    sub?: ReactNode;
    children: ReactNode;
    aside?: boolean;
}) {
    return (
        <div className="flex min-h-dvh">
            <main className="flex flex-1 items-center justify-center p-6">
                <motion.div
                    initial={{ opacity: 0, y: 6 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.22 }}
                    className="w-full max-w-sm space-y-5"
                >
                    <Logo />
                    <div className="space-y-2">
                        <h1 className="text-2xl font-bold">
                            <BlurText key={title} text={title} animateBy="words" delay={60} direction="top" />
                        </h1>
                        {sub && <p className="leading-relaxed text-muted-foreground">{sub}</p>}
                    </div>
                    {children}
                </motion.div>
            </main>
            {aside && (
                <aside
                    className="hidden w-[42%] max-w-2xl flex-col justify-end gap-7 bg-[#1C1917] p-14 text-[#F5F5F4] lg:flex"
                    aria-hidden
                >
                    <div className="space-y-3.5 rounded-xl border border-[#3A3532] bg-[#262220] p-5">
                        {[
                            ['Juliana Prado', 'Release 3.8 vai pra loja quinta.', false],
                            ['Carla Mendes', '@Gabriel revisa o ETA antes da daily?', true],
                            ['Tiago Lima', 'PR #482 aprovado.', false],
                        ].map(([n, t, m]) => (
                            <motion.div
                                key={n as string}
                                initial={{ opacity: 0, x: -8 }}
                                animate={{ opacity: 1, x: 0 }}
                                transition={{ ...fast, delay: 0.3 + (m ? 0.15 : 0) }}
                                className="flex gap-2.5"
                            >
                                <span
                                    className={cn('size-7 shrink-0 rounded-md', m ? 'bg-[#BE123C]' : 'bg-[#57534E]')}
                                />
                                <span>
                                    <strong className="block">{n}</strong>
                                    <span className={m ? 'text-[#FDA4AF]' : 'text-[#D6D3D1]'}>{t}</span>
                                </span>
                            </motion.div>
                        ))}
                    </div>
                    <p className="text-3xl leading-tight font-bold">
                        Conversas por canal, decisões que ficam registradas.
                    </p>
                    <p className="text-[15px] leading-relaxed text-[#A8A29E]">
                        Threads, busca com filtros e arquivos no mesmo lugar.
                    </p>
                </aside>
            )}
        </div>
    );
}

export function FieldError({ id, error }: { id: string; error?: string }) {
    return (
        <AnimatePresence>
            {error && (
                <motion.p
                    id={id}
                    role="alert"
                    initial={{ opacity: 0, height: 0 }}
                    animate={{ opacity: 1, height: 'auto' }}
                    exit={{ opacity: 0, height: 0 }}
                    transition={fast}
                    className="flex items-center gap-1.5 text-xs text-destructive"
                >
                    <CircleAlert className="size-3.5 shrink-0" />
                    {error}
                </motion.p>
            )}
        </AnimatePresence>
    );
}

export function Field({
    id,
    label,
    error,
    aux,
    ...props
}: ComponentProps<typeof Input> & { id: string; label: string; error?: string; aux?: ReactNode }) {
    return (
        <div className="space-y-1.5">
            <div className="flex justify-between">
                <Label htmlFor={id}>{label}</Label>
                {aux}
            </div>
            <Input
                id={id}
                className="h-9.5"
                aria-invalid={!!error}
                aria-describedby={error ? `${id}-e` : undefined}
                {...props}
            />
            <FieldError id={`${id}-e`} error={error} />
        </div>
    );
}

export const emailOk = (e: string) => /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(e);
