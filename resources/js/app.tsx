import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { MotionConfig } from 'motion/react';
import Shell from '@/components/shell';
import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';

// Pages outside the workspace Shell.
const standalone = (name: string) =>
    name.startsWith('Auth/') || name === 'Workspaces/Create' || name === 'Workspaces/Invite' || name === 'Error';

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
    layout: (name) => (standalone(name) ? undefined : Shell),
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
