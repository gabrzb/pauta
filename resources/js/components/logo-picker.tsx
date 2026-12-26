import { useRef, useState } from 'react';
import { router } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Logo } from '@/components/logo';
import { usePlatform } from '@/lib/platform';
import { t } from '@/lang';

export function LogoPicker() {
    const { logo } = usePlatform();
    const [error, setError] = useState<string>();
    const picker = useRef<HTMLInputElement>(null);
    const send = (file?: File) => {
        if (!file) return;
        setError(undefined);
        router.post(
            '/superadmin/logo',
            { logo: file },
            { preserveScroll: true, preserveState: true, onError: (e) => setError(e.logo) },
        );
    };

    return (
        <div className="space-y-1.5">
            <p className="text-sm font-medium">{t.setup.logo}</p>
            <div className="flex flex-wrap items-center gap-4">
                <Logo />
                <input
                    ref={picker}
                    type="file"
                    accept="image/png,image/jpeg"
                    className="hidden"
                    aria-label={t.setup.logoFile}
                    onChange={(e) => {
                        send(e.target.files?.[0]);
                        e.target.value = '';
                    }}
                />
                <Button type="button" variant="outline" size="sm" onClick={() => picker.current?.click()}>
                    {t.setup.changeLogo}
                </Button>
                {logo && (
                    <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => router.delete('/superadmin/logo', { preserveScroll: true, preserveState: true })}
                    >
                        {t.setup.removeLogo}
                    </Button>
                )}
            </div>
            <p className="text-xs text-muted-foreground">{t.setup.logoHelp}</p>
            {error && (
                <p role="alert" className="text-xs text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}
