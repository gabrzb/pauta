import { useRef, useState } from 'react';
import { router, useForm } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { Field, Logo } from '@/layouts/auth-layout';
import { Section } from '@/layouts/superadmin-layout';
import { usePlatform } from '@/lib/platform';

interface Props {
    settings: {
        name: string;
        invite_only: boolean;
        max_file_mb: number;
        invite_days: number;
        code_days: number;
        storage_gb: number | null;
    };
}

/** The numbers are empty while the person retypes them. */
interface Form {
    name: string;
    invite_only: boolean;
    max_file_mb: number | '';
    invite_days: number | '';
    code_days: number | '';
    storage_gb: number | '';
}

export default function Settings({ settings }: Props) {
    const form = useForm<Form>({ ...settings, storage_gb: settings.storage_gb ?? '' });
    const { logo } = usePlatform();
    const [logoError, setLogoError] = useState<string>();
    const picker = useRef<HTMLInputElement>(null);
    const sendLogo = (file?: File) => {
        if (!file) return;
        setLogoError(undefined);
        router.post('/superadmin/logo', { logo: file }, { preserveScroll: true, onError: (e) => setLogoError(e.logo) });
    };
    const number = (key: 'max_file_mb' | 'invite_days' | 'code_days' | 'storage_gb') => ({
        id: key,
        type: 'number',
        min: 1,
        value: form.data[key],
        onChange: (e: React.ChangeEvent<HTMLInputElement>) =>
            form.setData(key, e.target.value === '' ? '' : Number(e.target.value)),
        error: form.errors[key],
    });

    return (
        <form
            className="p-4 md:p-8"
            noValidate
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((data) => ({ ...data, storage_gb: data.storage_gb === '' ? null : data.storage_gb }));
                form.put('/superadmin/settings', { preserveScroll: true, onSuccess: () => form.setDefaults() });
            }}
        >
            <h1 className="pb-5 text-xl font-bold md:text-[22px]">Geral</h1>
            <Section title="Identidade" desc="Aparece no login, na aba do navegador e nos e-mails.">
                <Field
                    id="name"
                    label="Nome da plataforma"
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <div className="space-y-1.5">
                    <p className="text-sm font-medium">Logo</p>
                    <div className="flex flex-wrap items-center gap-4">
                        <Logo />
                        <input
                            ref={picker}
                            type="file"
                            accept="image/png,image/jpeg"
                            className="hidden"
                            aria-label="Arquivo do logo"
                            onChange={(e) => {
                                sendLogo(e.target.files?.[0]);
                                e.target.value = '';
                            }}
                        />
                        <Button type="button" variant="outline" size="sm" onClick={() => picker.current?.click()}>
                            Trocar logo
                        </Button>
                        {logo && (
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => router.delete('/superadmin/logo', { preserveScroll: true })}
                            >
                                Remover logo
                            </Button>
                        )}
                    </div>
                    <p className="text-xs text-muted-foreground">PNG ou JPG de até 2 MB. A troca vale na hora.</p>
                    {logoError && (
                        <p role="alert" className="text-xs text-destructive">
                            {logoError}
                        </p>
                    )}
                </div>
            </Section>
            <Section title="Cadastro">
                <label className="flex items-center justify-between gap-6">
                    <span>
                        <span className="block font-medium">Só por convite</span>
                        <span className="text-xs text-muted-foreground">
                            Quem não recebeu convite não consegue criar conta. Quem já tem conta continua entrando.
                        </span>
                    </span>
                    <Switch checked={form.data.invite_only} onCheckedChange={(on) => form.setData('invite_only', on)} />
                </label>
            </Section>
            <Section
                title="Limites"
                desc="Valem para todos os workspaces, a partir dos próximos envios, convites e códigos."
            >
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label="Tamanho por arquivo (MB)" {...number('max_file_mb')} />
                    <Field label="Espaço por workspace (GB)" placeholder="Sem limite" {...number('storage_gb')} />
                    <Field label="Validade dos convites (dias)" {...number('invite_days')} />
                    <Field label="Validade dos códigos (dias)" {...number('code_days')} />
                </div>
            </Section>
            <div className="flex border-t pt-5">
                <Button type="submit" disabled={form.processing || !form.isDirty}>
                    Salvar alterações
                </Button>
            </div>
        </form>
    );
}
