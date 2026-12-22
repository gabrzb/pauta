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
import type { Prefs } from '@/types';

// Pages outside the workspace Shell.
const standalone = (name: string) =>
    name.startsWith('Auth/') ||
    name === 'Workspaces/Join' ||
    name === 'Workspaces/None' ||
    name === 'Workspaces/Invite' ||
    name === 'Error';

// Pages of the admin area: the admin menu takes the place of the workspace's.
const admin = (name: string) =>
    name === 'People/Members' ||
    name === 'People/Employees' ||
    name === 'Access/Profiles' ||
    name.startsWith('Groups/');

// The server's toasts: "success" is the prototype's toast.success, "toast" a plain notice.
router.on('flash', (event) => {
    const { success, toast: notice } = event.detail.flash;
    if (typeof success === 'string') toast.success(success);
    if (typeof notice === 'string') toast(notice);
});

// Without a Reverb key (BROADCAST_CONNECTION=log) the app works without real time.
if (import.meta.env.VITE_REVERB_APP_KEY) {
    configureEcho({ broadcaster: 'reverb', namespace: false });
    socketId.resolveUsing(() => echo().socketId());
}

// The root view paints the saved theme and density; these follow a change made on the Preferências page.
const html = document.documentElement;
const dark = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () =>
    html.classList.toggle(
        'dark',
        html.dataset.theme === 'escuro' || (html.dataset.theme === 'sistema' && dark.matches),
    );
dark.addEventListener('change', applyTheme);
router.on('success', (event) => {
    const prefs = (event.detail.page.props as { prefs?: Prefs }).prefs;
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
        // reducedMotion="user": Motion turns transforms off when the system asks for reduced motion
        <MotionConfig reducedMotion="user" transition={{ duration: 0.2 }}>
            <TooltipProvider delay={400}>
                {app}
                <Toaster position="top-right" duration={3000} />
            </TooltipProvider>
        </MotionConfig>
    ),
});
