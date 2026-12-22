import { usePage } from '@inertiajs/react';

export interface Platform {
    name: string;
    logo: string;
    maxFileMb: number;
    inviteDays: number;
    codeDays: number;
}

export const usePlatform = () => usePage<{ platform: Platform }>().props.platform;

export const days = (n: number) => (n === 1 ? '1 dia' : `${n} dias`);
