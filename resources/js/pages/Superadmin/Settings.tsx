import { useForm } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { Field, Logo } from '@/layouts/auth-layout';
import { Section } from '@/layouts/superadmin-layout';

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

export default function Settings({ settings }: Props) {
    const form = useForm({ ...settings, storage_gb: settings.storage_gb ?? '' });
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
        <form className="p-4 md:p-8" noValidate onSubmit={(e) => e.preventDefault()}>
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
                        {/* shortcut: the page doesn't save yet, the next step of the panel turns this on */}
                        <Button type="button" variant="outline" size="sm" disabled>
                            Trocar logo
                        </Button>
                    </div>
                    <p className="text-xs text-muted-foreground">PNG, JPG ou WebP.</p>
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
                <Button type="submit" disabled>
                    Salvar alterações
                </Button>
            </div>
        </form>
    );
}
