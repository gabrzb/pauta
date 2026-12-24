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
    ['Ctrl K', 'Busca global'],
    ['Alt ↑ / ↓', 'Conversa anterior / próxima'],
    ['Tab até a mensagem, R', 'Responder na thread'],
    ['Q', 'Responder à mensagem em foco'],
    ['E', 'Editar sua mensagem em foco'],
    ['S', 'Salvar mensagem em foco'],
    ['Esc', 'Fechar painel lateral'],
    ['Ctrl B / Ctrl I', 'Negrito / itálico no composer'],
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
                onError: () => toast.error('Não foi possível salvar as preferências'),
            },
        );
    };
    const notifyOn = (on: boolean) => {
        if (on && 'Notification' in window && Notification.permission === 'default')
            void Notification.requestPermission();
    };

    return (
        <>
            <PageHeader title="Preferências" sub="Valem só para você" />
            <div className="flex-1 overflow-y-auto p-4 md:p-6">
                <Tabs defaultValue="aparencia" className="md:max-w-2xl">
                    <TabsList className="max-w-full justify-start overflow-x-auto max-md:w-full">
                        <TabsTrigger value="aparencia">Aparência</TabsTrigger>
                        <TabsTrigger value="notificacoes">Notificações</TabsTrigger>
                        <TabsTrigger value="mensagens">Mensagens</TabsTrigger>
                        <TabsTrigger value="seguranca">Segurança</TabsTrigger>
                    </TabsList>
                    <TabsContent value="aparencia" className="mt-4">
                        <Row title="Tema" desc="“Sistema” segue a configuração do seu aparelho.">
                            <Seg
                                label="Tema"
                                value={p.theme}
                                onChange={(theme) => setPrefs({ theme })}
                                options={[
                                    ['claro', 'Claro'],
                                    ['escuro', 'Escuro'],
                                    ['sistema', 'Sistema'],
                                ]}
                            />
                        </Row>
                        <Row title="Densidade" desc="Compacta mostra mais mensagens por tela.">
                            <Seg
                                label="Densidade"
                                value={p.density}
                                onChange={(density) => setPrefs({ density })}
                                options={[
                                    ['compacta', 'Compacta'],
                                    ['confortavel', 'Confortável'],
                                ]}
                            />
                        </Row>
                    </TabsContent>
                    <TabsContent value="notificacoes" className="mt-4">
                        <Row title="Notificar sobre">
                            <Seg<Prefs['notify']>
                                label="Notificar sobre"
                                value={p.notify}
                                onChange={(notify) => (notifyOn(notify !== 'nada'), setPrefs({ notify }))}
                                options={[
                                    ['tudo', 'Todas as mensagens'],
                                    ['mencoes', 'Menções e DMs'],
                                    ['nada', 'Nada'],
                                ]}
                            />
                        </Row>
                        <Row title="Som ao receber menção">
                            <Switch
                                checked={p.sound}
                                onCheckedChange={(sound) => setPrefs({ sound })}
                                aria-label="Som ao receber menção"
                            />
                        </Row>
                        <Row title="Resumo por e-mail" desc="Menções não lidas há mais de 1 hora.">
                            <Switch
                                checked={p.email}
                                onCheckedChange={(email) => setPrefs({ email })}
                                aria-label="Resumo por e-mail"
                            />
                        </Row>
                        <Row title="Não perturbe" desc="Sem notificações nesse intervalo, todos os dias.">
                            <div className="flex items-center gap-2">
                                <Input
                                    type="time"
                                    aria-label="Início"
                                    className="w-28"
                                    value={p.quietFrom}
                                    onChange={(e) => setPrefs({ quietFrom: e.target.value })}
                                />
                                até
                                <Input
                                    type="time"
                                    aria-label="Fim"
                                    className="w-28"
                                    value={p.quietTo}
                                    onChange={(e) => setPrefs({ quietTo: e.target.value })}
                                />
                            </div>
                        </Row>
                    </TabsContent>
                    <TabsContent value="mensagens" className="mt-4">
                        <Row title="Enter envia a mensagem" desc="Desligado: Enter quebra linha e Ctrl+Enter envia.">
                            <Switch
                                checked={p.enterSends}
                                onCheckedChange={(enterSends) => setPrefs({ enterSends })}
                                aria-label="Enter envia"
                            />
                        </Row>
                        <div className="mt-6 rounded-lg border bg-card p-4 max-md:hidden">
                            <h2 className="mb-2 font-semibold">Atalhos de teclado</h2>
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
                    <TabsContent value="seguranca" className="mt-4">
                        <Security security={security} />
                    </TabsContent>
                </Tabs>
            </div>
        </>
    );
}
