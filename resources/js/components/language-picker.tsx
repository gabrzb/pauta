import { router, usePage } from '@inertiajs/react';
import { toast } from 'sonner';
import { NativeSelect } from '@/components/native-select';
import { LANGUAGES, t } from '@/lang';
import type { Language } from '@/types';

export const languageOptions = Object.entries(LANGUAGES).map(([value, label]) => ({ value, label }));

export function LanguagePicker({ className }: { className?: string }) {
    const { own, general } = usePage<{ language: Language }>().props.language;
    return (
        <NativeSelect
            aria-label={t.common.language}
            value={own ?? ''}
            onChange={(language) =>
                router.put(
                    '/language',
                    { language },
                    { preserveScroll: true, onError: () => toast.error(t.common.languageFailed) },
                )
            }
            className={className}
            empty={t.common.platformLanguage(LANGUAGES[general])}
            options={languageOptions}
        />
    );
}
