import { useEffect, useMemo, useState, type ReactNode } from 'react';
import { router } from '@inertiajs/react';
import { AnimatePresence, motion } from 'motion/react';
import { WifiOff, LogOut } from 'lucide-react';
import { lastWorkspace, usePanel, useWorkspace, inDms, isCurrent } from '@/lib/workspace';
import { PageLoading, usePendingPath } from '@/components/loading';
import { useSlide, isListPath } from '@/lib/slide';
import { cn, fast } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { BackToWorkspace, SideMenu } from '@/components/side-menu';
import { DmList } from '@/components/dms';
import { SearchDialog } from '@/components/search';
import { RightPanel } from '@/components/panel';
import { Realtime } from '@/components/realtime';
import { echoIsConfigured } from '@laravel/echo-react';
import { t } from '@/lang';

import { SETTINGS } from '@/lib/menus';
import { WorkspaceActionsContext, serverActions } from '@/lib/workspace-actions';
import { Rail } from '@/components/rail';
import { SidebarContent } from '@/components/sidebar';
import { BottomNav } from '@/components/bottom-nav';

function SettingsMenu() {
    const { ws } = useWorkspace();
    return (
        <SideMenu
            className="max-md:hidden"
            label={t.workspace.settings}
            base={`/w/${ws}`}
            items={SETTINGS}
            top={<BackToWorkspace />}
            bottom={
                <Button
                    variant="ghost"
                    className="mt-auto justify-start px-2.5 text-muted-foreground"
                    onClick={() => router.post('/logout')}
                >
                    <LogOut />
                    {t.common.logOut}
                </Button>
            }
        />
    );
}

function useOnline() {
    const [online, setOnline] = useState(navigator.onLine);
    useEffect(() => {
        const up = () => setOnline(true);
        const down = () => setOnline(false);
        addEventListener('online', up);
        addEventListener('offline', down);
        return () => (removeEventListener('online', up), removeEventListener('offline', down));
    }, []);
    return online;
}

export function OfflineBanner() {
    const online = useOnline();
    const { messages } = useWorkspace();
    const queued = messages.filter((m) => m.status === 'queued').length;
    return (
        <AnimatePresence>
            {!online && (
                <motion.div
                    role="status"
                    initial={{ height: 0 }}
                    animate={{ height: 'auto' }}
                    exit={{ height: 0 }}
                    transition={fast}
                    className="overflow-hidden bg-foreground text-background"
                >
                    <p className="flex items-center gap-2 px-4 py-1.5 text-xs">
                        <WifiOff className="size-3.5" /> {t.workspace.offline}
                        {queued > 0 && <strong className="ml-auto">{t.workspace.queued(queued)}</strong>}
                    </p>
                </motion.div>
            )}
        </AnimatePresence>
    );
}

export default function Shell({ children }: { children: ReactNode }) {
    const [search, setSearch] = useState(false);
    const [panel, setPanel] = usePanel();
    const s = useWorkspace();
    const ws = s.ws;
    const pathname = s.url.split('?')[0];
    const dms = inDms(s);
    const settings = SETTINGS.some((i) => isCurrent(s.url, `/w/${ws}${i.to}`));
    const pending = usePendingPath();
    const slide = useSlide(pathname, `/w/${ws}${dms ? '/dms' : ''}`, !!panel);
    const home = isListPath(pathname) && !slide.entering && (!pending || isListPath(pending));

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                setSearch((v) => !v);
            }
            if (e.key === 'Escape' && panel && !document.querySelector('[role=dialog]')) setPanel(null);
            if (e.altKey && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
                e.preventDefault();
                const ids = s.convs.map((c) => c.id);
                const cur = ids.indexOf(pathname.split('/c/')[1]?.split('/')[0]);
                const next = e.key === 'ArrowDown' ? ids[(cur + 1) % ids.length] : ids.at(Math.max(cur, 0) - 1);
                if (next) router.visit(`/w/${ws}/c/${next}`);
            }
        };
        addEventListener('keydown', onKey);
        return () => removeEventListener('keydown', onKey);
    }, [panel, setPanel, s.convs, pathname, ws]);

    const { name, initials } = s.workspace;
    useEffect(() => lastWorkspace.set({ name, initials }), [name, initials]);

    const actions = useMemo(() => serverActions(ws, s.me.id, s.messages, s.saved), [ws, s.me.id, s.messages, s.saved]);

    return (
        <WorkspaceActionsContext.Provider value={actions}>
            <div className="group/shell flex h-dvh flex-col">
                <a
                    href="#content"
                    className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:m-2 focus:rounded focus:bg-primary focus:px-3 focus:py-1.5 focus:text-primary-foreground"
                >
                    {t.workspace.skip}
                </a>
                {ws && echoIsConfigured() && <Realtime />}
                <OfflineBanner />
                <div className="relative flex min-h-0 flex-1 max-md:overflow-hidden">
                    {settings ? (
                        <SettingsMenu />
                    ) : (
                        <>
                            <Rail />
                            <aside
                                className={cn(
                                    'w-full shrink-0 flex-col border-sidebar-border bg-sidebar md:flex md:w-66 md:border-r',
                                    home || slide.open ? 'flex' : 'hidden',
                                )}
                            >
                                {dms ? <DmList /> : <SidebarContent onSearch={() => setSearch(true)} />}
                            </aside>
                        </>
                    )}
                    <main
                        id="content"
                        {...slide.page}
                        className={cn(
                            'min-w-0 flex-1 touch-pan-y flex-col bg-background max-md:absolute max-md:inset-0 max-md:z-20 md:relative',
                            panel ? 'hidden lg:flex' : home ? 'hidden md:flex' : 'flex',
                            slide.open && 'max-md:shadow-xl',
                        )}
                    >
                        {children}
                        <PageLoading path={pending ?? slide.entering} />
                    </main>
                    <AnimatePresence mode="wait">
                        {panel && (
                            <motion.aside
                                key={panel.split(':')[0]}
                                initial={{ opacity: 0, x: 16 }}
                                animate={{ opacity: 1, x: 0 }}
                                exit={{ opacity: 0, x: 16 }}
                                transition={fast}
                                aria-label={t.workspace.sidePanel}
                                className={cn(
                                    'flex w-full shrink-0 flex-col bg-background md:w-auto md:min-w-0 md:flex-1 lg:flex-none lg:border-l',
                                    dms ? 'lg:w-75' : 'lg:w-80 xl:w-96',
                                )}
                            >
                                <RightPanel spec={panel} onClose={() => setPanel(null)} />
                            </motion.aside>
                        )}
                    </AnimatePresence>
                </div>
                <BottomNav onSearch={() => setSearch(true)} />
                <SearchDialog open={search} onOpenChange={setSearch} />
            </div>
        </WorkspaceActionsContext.Provider>
    );
}
