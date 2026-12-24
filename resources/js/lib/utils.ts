import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
    return twMerge(clsx(inputs));
}

export const isPhone = () => !matchMedia('(min-width: 48rem)').matches;

export const fast = { duration: 0.18, ease: [0.2, 0, 0, 1] as const };

export const emailOk = (e: string) => /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(e);
