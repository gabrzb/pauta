import { cn } from '@/lib/utils';

const AUTA =
    'M284 0h4a90 90 0 0 1 90 90v80q0 10-10 10h-84a90 90 0 0 1 0-180z m0 47a43 43 0 1 0 0 86 43 43 0 1 0 0-86z m116-37q0-10 10-10h34q10 0 10 10v86a30 30 0 0 0 60 0v-86q0-10 10-10h34q10 0 10 10v86a84 84 0 0 1-168 0z m214-54q0-10 10-10h34q10 0 10 10v44h30q10 0 10 10v26q0 10-10 10h-30v60q0 26 26 26h4q10 0 10 10v28q0 10-10 10h-14a70 70 0 0 1-70-70v-64h-24q-10 0-10-10v-26q0-10 10-10h24z m192 44h4a90 90 0 0 1 90 90v80q0 10-10 10h-84a90 90 0 0 1 0-180z m0 47a43 43 0 1 0 0 86 43 43 0 1 0 0-86z';
const P =
    'M0 90a90 90 0 0 1 90-90h4a90 90 0 0 1 0 180c-11 0-21-2-30-6-2 32-22 60-56 76-5 2-8 0-8-5z m138-6a43 43 0 1 0-30 41c5 6 13 11 23 14 4 1 7-1 7-5z';

export function Wordmark({ className }: { className?: string }) {
    return (
        <svg
            viewBox="0 -54 900 305"
            role="img"
            aria-label="Pauta"
            className={cn('w-28 shrink-0 fill-primary', className)}
        >
            <path fillRule="evenodd" d={P} />
            <path fillRule="evenodd" d={AUTA} />
        </svg>
    );
}

/** The wordmark without its P, which the login page draws large around the form. */
export function Auta({ className }: { className?: string }) {
    return (
        <svg viewBox="194 -54 706 234" aria-hidden className={className}>
            <path fillRule="evenodd" d={AUTA} />
        </svg>
    );
}
