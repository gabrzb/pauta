import '../css/app.css';
import { createInertiaApp, router, socketId } from '@inertiajs/react';
import { configureEcho, echo } from '@laravel/echo-react';
import { MotionConfig } from 'motion/react';
import { toast } from 'sonner';
import Shell from '@/components/shell';
import AdminLayout from '@/layouts/admin-layout';
import SuperadminLayout from '@/layouts/superadmin-layout';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { visitOptions } from '@/lib/transitions';
import { locale } from '@/lang';
import type { Language, Prefs } from '@/types';

const standalone = (name: string) =>
    name.startsWith('Auth/') ||
    name === 'Workspaces/Join' ||
    name === 'Workspaces/None' ||
    name === 'Workspaces/Invite' ||
    name === 'Setup' ||
    name === 'Error';

const admin = (name: string) =>
    name === 'People/Members' ||
    name === 'People/Employees' ||
    name === 'Access/Profiles' ||
    name.startsWith('Groups/');

router.on('flash', (event) => {
    const { success, toast: notice } = event.detail.flash;
    if (typeof success === 'string') toast.success(success);
    if (typeof notice === 'string') toast(notice);
});

if (import.meta.env.VITE_REVERB_APP_KEY) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
        // One image serves every install, so without a host in the build the page's own is used.
        wsHost: import.meta.env.VITE_REVERB_HOST ?? location.hostname,
    });
    socketId.resolveUsing(() => echo().socketId());
}

const html = document.documentElement;
const dark = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () => {
    const on = html.classList.toggle(
        'dark',
        html.dataset.theme === 'dark' || (html.dataset.theme === 'system' && dark.matches),
    );
    document.querySelector('[name=theme-color]')?.setAttribute('content', on ? '#1c1917' : '#fafaf9');
};
dark.addEventListener('change', applyTheme);
router.on('success', (event) => {
    const { prefs, language } = event.detail.page.props as { prefs?: Prefs; language?: Language };
    // The texts of one language are loaded with the page.
    if (language && language.tag !== locale) return location.reload();
    if (!prefs) return;
    html.dataset.theme = prefs.theme;
    html.dataset.density = prefs.density;
    applyTheme();
});

void createInertiaApp({
    serverHead: true,
    defaults: { visitOptions },
    progress: {
        color: '#BE123C',
    },
    layout: (name) => {
        if (standalone(name)) return undefined;
        if (name.startsWith('Superadmin/')) return SuperadminLayout;
        return admin(name) ? AdminLayout : Shell;
    },
    withApp: (app) => (
        <MotionConfig reducedMotion="user" transition={{ duration: 0.2 }}>
            <TooltipProvider delay={400}>
                {app}
                <Toaster position="top-right" duration={3000} />
            </TooltipProvider>
        </MotionConfig>
    ),
});
