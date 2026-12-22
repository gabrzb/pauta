import type { VisitOptions } from '@inertiajs/core';

/** Where the person is: outside, in the superadmin area or in one workspace. */
const place = () => location.pathname.match(/^\/(superadmin|w\/[^/]+)/)?.[0] ?? '';

/**
 * Animates the change of page (app.css has the animations). What updates the page in place, such as
 * a filter, a panel or a message sent, stays as it is.
 */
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
