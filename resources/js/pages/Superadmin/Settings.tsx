import { useForm } from '@inertiajs/react';
import { LogoPicker } from '@/components/logo-picker';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { Field } from '@/components/field';
import { Section } from '@/components/setting-row';
import { Label } from '@/components/ui/label';
import { LANGUAGES, t } from '@/lang';

interface Props {
    settings: {
        name: string;
        language: string;
        invite_only: boolean;
        max_file_mb: number;
        invite_days: number;
        code_days: number;
        storage_gb: number | null;
    };
}

interface Form {
    name: string;
    language: string;
    invite_only: boolean;
    max_file_mb: number | '';
    invite_days: number | '';
    code_days: number | '';
    storage_gb: number | '';
}

export default function Settings({ settings }: Props) {
    const form = useForm<Form>({ ...settings, storage_gb: settings.storage_gb ?? '' });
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
            <h1 className="pb-5 text-xl font-bold md:text-[22px]">{t.common.general}</h1>
            <Section title={t.platform.identity} desc={t.platform.identityDesc}>
                <Field
                    id="name"
                    label={t.common.platformName}
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <div className="space-y-1.5">
                    <Label htmlFor="language">{t.common.language}</Label>
                    <select
                        id="language"
                        value={form.data.language}
                        onChange={(e) => form.setData('language', e.target.value)}
                        className="h-9 w-full rounded-md border bg-background px-2"
                    >
                        {Object.entries(LANGUAGES).map(([code, name]) => (
                            <option key={code} value={code}>
                                {name}
                            </option>
                        ))}
                    </select>
                    <p className="text-xs text-muted-foreground">{t.platform.languageHelp}</p>
                </div>
                <LogoPicker />
            </Section>
            <Section title={t.platform.signUp}>
                <label className="flex items-center justify-between gap-6">
                    <span>
                        <span className="block font-medium">{t.platform.inviteOnly}</span>
                        <span className="text-xs text-muted-foreground">{t.platform.inviteOnlyHelp}</span>
                    </span>
                    <Switch checked={form.data.invite_only} onCheckedChange={(on) => form.setData('invite_only', on)} />
                </label>
            </Section>
            <Section title={t.platform.limits} desc={t.platform.limitsDesc}>
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label={t.platform.fileSize} {...number('max_file_mb')} />
                    <Field label={t.platform.space} placeholder={t.platform.noLimit} {...number('storage_gb')} />
                    <Field label={t.platform.inviteDays} {...number('invite_days')} />
                    <Field label={t.platform.codeDays} {...number('code_days')} />
                </div>
            </Section>
            <div className="flex border-t pt-5">
                <Button type="submit" disabled={form.processing || !form.isDirty}>
                    {t.common.saveChanges}
                </Button>
            </div>
        </form>
    );
}
