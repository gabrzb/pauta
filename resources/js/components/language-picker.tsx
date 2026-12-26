import { router, usePage } from '@inertiajs/react';
import { toast } from 'sonner';
import { LANGUAGES, t } from '@/lang';
import { cn } from '@/lib/utils';
import type { Language } from '@/types';

export function LanguagePicker({ className }: { className?: string }) {
    const { own, general } = usePage<{ language: Language }>().props.language;
    return (
        <select
            aria-label={t.common.language}
            value={own ?? ''}
            onChange={(e) =>
                router.put(
                    '/language',
                    { language: e.target.value },
                    { preserveScroll: true, onError: () => toast.error(t.common.languageFailed) },
                )
            }
            className={cn('h-8 rounded-md border bg-background px-2', className)}
        >
            <option value="">{t.common.platformLanguage(LANGUAGES[general])}</option>
            {Object.entries(LANGUAGES).map(([code, name]) => (
                <option key={code} value={code}>
                    {name}
                </option>
            ))}
        </select>
    );
}
