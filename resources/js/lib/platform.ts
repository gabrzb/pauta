import { usePage } from '@inertiajs/react';

/** What the superadmin set for the whole platform, on every page. */
export interface Platform {
    name: string;
    /** The logo's address, or empty for the built-in one. */
    logo: string;
    maxFileMb: number;
    inviteDays: number;
    codeDays: number;
}

export const usePlatform = () => usePage<{ platform: Platform }>().props.platform;

export const days = (n: number) => (n === 1 ? '1 dia' : `${n} dias`);
