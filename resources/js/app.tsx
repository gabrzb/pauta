import '../css/app.css';
import { createInertiaApp, router, socketId } from '@inertiajs/react';
import { configureEcho, echo } from '@laravel/echo-react';
import { MotionConfig } from 'motion/react';
import { toast } from 'sonner';
import Shell from '@/components/shell';
import AdminLayout from '@/layouts/admin-layout';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';

// Pages outside the workspace Shell.
const standalone = (name: string) =>
    name.startsWith('Auth/') || name === 'Workspaces/Create' || name === 'Workspaces/Invite' || name === 'Error';

// Pages of the admin area, inside the Shell and the admin menu.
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

// shortcut: the theme follows the system only; the person's theme preference arrives in Task 14
const dark = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () => document.documentElement.classList.toggle('dark', dark.matches);
applyTheme();
dark.addEventListener('change', applyTheme);

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#BE123C',
    },
    layout: (name) => (standalone(name) ? undefined : admin(name) ? [Shell, AdminLayout] : Shell),
    withApp: (app) => (
        // reducedMotion="user": Motion turns transforms off when the system asks for reduced motion
        <MotionConfig reducedMotion="user" transition={{ duration: 0.2 }}>
            <TooltipProvider delay={400}>
                {app}
                <Toaster position="bottom-right" duration={3000} />
            </TooltipProvider>
        </MotionConfig>
    ),
});
