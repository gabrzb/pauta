import type * as en from './en';

type Messages = { [Area in keyof typeof en]: (typeof en)[Area] };

const catalogs: Record<string, () => Promise<Messages>> = {
    en: () => import('./en'),
    pt: () => import('./pt'),
    es: () => import('./es'),
};

export const LANGUAGES = { pt: 'Português', en: 'English', es: 'Español' };

export const locale = document.documentElement.lang || 'en';

export const t = await (catalogs[locale.slice(0, 2)] ?? catalogs.en)();
