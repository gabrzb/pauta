import { usePage } from '@inertiajs/react';

export interface Platform {
    name: string;
    logo: string;
    maxFileMb: number;
    inviteDays: number;
    codeDays: number;
}

export const usePlatform = () => usePage<{ platform: Platform }>().props.platform;

export const inApp = () => typeof navigator !== 'undefined' && navigator.userAgent.includes('PautaApp');

// Android's web view hands target="_blank" to Chrome even when the app has opened it.
export const newTab = inApp() ? {} : { target: '_blank', rel: 'noreferrer' };

export const inPhoneApp = () => inApp() && /Android|iPhone|iPad/.test(navigator.userAgent);

export const days = (n: number) => (n === 1 ? '1 dia' : `${n} dias`);
