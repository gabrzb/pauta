import type { VisitOptions } from '@inertiajs/core';

const place = () => location.pathname.match(/^\/(superadmin|w\/[^/]+)/)?.[0] ?? '';

export function visitOptions(_href: string, options: VisitOptions): VisitOptions {
    // Inertia sets preserveState on everything but a GET, so there it says nothing about the page.
    const stays = (options.method ?? 'get') === 'get' ? options.preserveState : options.preserveScroll;
    const inPlace = options.async || options.prefetch || options.only?.length || stays === true;
    if (inPlace || matchMedia('(prefers-reduced-motion: reduce)').matches) return {};
    // Read now: by the time the page changes, the address already has.
    const { pathname } = location;
    const from = place();
    return {
        viewTransition: (transition) => {
            void transition.updateCallbackDone.then(
                () => {
                    if (location.pathname === pathname) return transition.skipTransition();
                    document.documentElement.dataset.transition = place() === from ? 'page' : 'session';
                },
                () => {},
            );
        },
    };
}
