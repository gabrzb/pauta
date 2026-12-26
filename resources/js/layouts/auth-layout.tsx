import type { ReactNode } from 'react';
import { motion } from 'motion/react';
import BlurText from '@/components/BlurText';
import { LanguagePicker } from '@/components/language-picker';
import { Logo } from '@/components/logo';

export function AuthLayout({ title, sub, children }: { title: string; sub?: ReactNode; children: ReactNode }) {
    return (
        <main className="flex min-h-dvh items-center justify-center p-6">
            <motion.div
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.22 }}
                className="w-full max-w-sm space-y-5"
            >
                <Logo />
                <div className="space-y-2">
                    <h1 className="text-2xl font-bold">
                        <BlurText key={title} text={title} />
                    </h1>
                    {sub && <p className="leading-relaxed text-muted-foreground">{sub}</p>}
                </div>
                {children}
                <LanguagePicker className="bg-transparent text-xs text-muted-foreground" />
            </motion.div>
        </main>
    );
}
