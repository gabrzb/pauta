import type * as en from './en';

export type Messages = { [Area in keyof typeof en]: (typeof en)[Area] };

declare global {
    var messages: Messages;
}

export const LANGUAGES = { pt: 'Português', en: 'English', es: 'Español' };

export const locale = document.documentElement.lang || 'en';

// Set by <language>/load.ts, a script before this one: with a top-level await here, older WebKits show a blank page.
export const t = globalThis.messages;
