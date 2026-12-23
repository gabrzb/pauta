import { usePage } from '@inertiajs/react';

export interface Platform {
    name: string;
    logo: string;
    maxFileMb: number;
    inviteDays: number;
    codeDays: number;
}

export const usePlatform = () => usePage<{ platform: Platform }>().props.platform;

/** Whether the site runs in the desktop or phone app, which names itself in the user agent. */
export const inApp = () => typeof navigator !== 'undefined' && navigator.userAgent.includes('PautaApp');

export const days = (n: number) => (n === 1 ? '1 dia' : `${n} dias`);
