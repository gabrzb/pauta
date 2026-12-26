import { router } from '@inertiajs/react';
import { useState } from 'react';
import { toast } from 'sonner';
import { PageHeader } from '@/components/page';
import { Security, type SecurityMethods } from '@/components/security';
import { Row } from '@/components/setting-row';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';
import type { Prefs } from '@/types';
import { LanguagePicker } from '@/components/language-picker';
import { t } from '@/lang';

function Seg<T extends string>({
    value,
    options,
    onChange,
    label,
}: {
    value: T;
    options: [T, string][];
    onChange: (v: T) => void;
    label: string;
}) {
    return (
        <div role="radiogroup" aria-label={label} className="flex shrink-0 rounded-lg border p-0.5">
            {options.map(([k, v]) => (
                <button
                    key={k}
                    type="button"
                    role="radio"
                    aria-checked={value === k}
                    onClick={() => onChange(k)}
                    className={cn(
                        'rounded-md px-2.5 py-1 text-xs max-md:h-9 max-md:text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring',
                        value === k
                            ? 'bg-foreground font-semibold text-background'
                            : 'text-muted-foreground hover:text-foreground',
                    )}
                >
                    {v}
                </button>
            ))}
        </div>
    );
}

const SHORTCUTS = [
    ['Ctrl K', t.preferences.shortcuts.search],
    ['Alt ↑ / ↓', t.preferences.shortcuts.switch],
    [t.preferences.shortcuts.threadKeys, t.chat.replyInThread],
    ['Q', t.preferences.shortcuts.reply],
    ['E', t.preferences.shortcuts.edit],
    ['S', t.preferences.shortcuts.save],
    ['Esc', t.preferences.shortcuts.close],
    ['Ctrl B / Ctrl I', t.preferences.shortcuts.format],
];

export default function Page({ security }: { security: SecurityMethods }) {
    const s = useWorkspace();
    const [p, setP] = useState(s.prefs);
    const setPrefs = (change: Partial<Prefs>) => {
        const next = { ...p, ...change };
        setP(next);
        // A time input is empty while the person types over it: save it once it's whole.
        if (!/^\d\d:\d\d$/.test(next.quietFrom) || !/^\d\d:\d\d$/.test(next.quietTo)) return;
        router.put(
            `/w/${s.ws}/preferences`,
            { ...next, timezone: Intl.DateTimeFormat().resolvedOptions().timeZone },
            {
                preserveScroll: true,
                preserveState: true,
                onError: () => toast.error(t.preferences.saveFailed),
            },
        );
    };
    const notifyOn = (on: boolean) => {
        if (on && 'Notification' in window && Notification.permission === 'default')
            void Notification.requestPermission();
    };

    return (
        <>
            <PageHeader title={t.common.preferences} sub={t.preferences.sub} />
            <div className="flex-1 overflow-y-auto p-4 md:p-6">
                <Tabs defaultValue="appearance" className="md:max-w-2xl">
                    <TabsList className="max-w-full justify-start overflow-x-auto max-md:w-full">
                        <TabsTrigger value="appearance">{t.preferences.appearance}</TabsTrigger>
                        <TabsTrigger value="notifications">{t.preferences.notifications}</TabsTrigger>
                        <TabsTrigger value="messages">{t.common.messages}</TabsTrigger>
                        <TabsTrigger value="security">{t.common.security}</TabsTrigger>
                    </TabsList>
                    <TabsContent value="appearance" className="mt-4">
                        <Row title={t.common.language} desc={t.preferences.languageDesc}>
                            <LanguagePicker />
                        </Row>
                        <Row title={t.preferences.theme} desc={t.preferences.themeDesc}>
                            <Seg
                                label={t.preferences.theme}
                                value={p.theme}
                                onChange={(theme) => setPrefs({ theme })}
                                options={[
                                    ['light', t.preferences.light],
                                    ['dark', t.preferences.dark],
                                    ['system', t.preferences.system],
                                ]}
                            />
                        </Row>
                        <Row title={t.preferences.density} desc={t.preferences.densityDesc}>
                            <Seg
                                label={t.preferences.density}
                                value={p.density}
                                onChange={(density) => setPrefs({ density })}
                                options={[
                                    ['compact', t.preferences.compact],
                                    ['comfortable', t.preferences.comfortable],
                                ]}
                            />
                        </Row>
                    </TabsContent>
                    <TabsContent value="notifications" className="mt-4">
                        <Row title={t.preferences.notifyAbout}>
                            <Seg<Prefs['notify']>
                                label={t.preferences.notifyAbout}
                                value={p.notify}
                                onChange={(notify) => (notifyOn(notify !== 'none'), setPrefs({ notify }))}
                                options={[
                                    ['all', t.preferences.allMessages],
                                    ['mentions', t.preferences.mentionsAndDms],
                                    ['none', t.preferences.nothing],
                                ]}
                            />
                        </Row>
                        <Row title={t.preferences.sound}>
                            <Switch
                                checked={p.sound}
                                onCheckedChange={(sound) => setPrefs({ sound })}
                                aria-label={t.preferences.sound}
                            />
                        </Row>
                        <Row title={t.preferences.digest} desc={t.preferences.digestDesc}>
                            <Switch
                                checked={p.email}
                                onCheckedChange={(email) => setPrefs({ email })}
                                aria-label={t.preferences.digest}
                            />
                        </Row>
                        <Row title={t.preferences.quiet} desc={t.preferences.quietDesc}>
                            <div className="flex items-center gap-2">
                                <Input
                                    type="time"
                                    aria-label={t.preferences.start}
                                    className="w-28"
                                    value={p.quietFrom}
                                    onChange={(e) => setPrefs({ quietFrom: e.target.value })}
                                />
                                {t.preferences.until}
                                <Input
                                    type="time"
                                    aria-label={t.preferences.end}
                                    className="w-28"
                                    value={p.quietTo}
                                    onChange={(e) => setPrefs({ quietTo: e.target.value })}
                                />
                            </div>
                        </Row>
                    </TabsContent>
                    <TabsContent value="messages" className="mt-4">
                        <Row title={t.preferences.enterTitle} desc={t.preferences.enterDesc}>
                            <Switch
                                checked={p.enterSends}
                                onCheckedChange={(enterSends) => setPrefs({ enterSends })}
                                aria-label={t.preferences.enterSends}
                            />
                        </Row>
                        <div className="mt-6 rounded-lg border bg-card p-4 max-md:hidden">
                            <h2 className="mb-2 font-semibold">{t.preferences.keyboard}</h2>
                            <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-1.5 text-sm">
                                {SHORTCUTS.map(([k, v]) => (
                                    <div key={k} className="contents">
                                        <dt>
                                            <kbd className="rounded border bg-muted px-1.5 font-mono text-xs">{k}</kbd>
                                        </dt>
                                        <dd className="text-muted-foreground">{v}</dd>
                                    </div>
                                ))}
                            </dl>
                        </div>
                    </TabsContent>
                    <TabsContent value="security" className="mt-4">
                        <Security security={security} />
                    </TabsContent>
                </Tabs>
            </div>
        </>
    );
}
