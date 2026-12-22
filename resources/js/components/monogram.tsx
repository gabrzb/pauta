import { useWorkspace } from '@/lib/workspace';

// One per workspace, in the order of the rail.
const COLORS = ['var(--primary)', '#0F766E', '#4D7C0F', '#1D4ED8', '#A16207', '#475569'];

/** The workspace's initials on its color, which tells companies apart in the lists that mix them. */
export function Monogram({ ws, size = 20 }: { ws: string; size?: number }) {
    const { workspaces } = useWorkspace();
    const i = workspaces.findIndex((w) => w.id === ws);
    return (
        <span
            aria-hidden
            className="inline-flex shrink-0 items-center justify-center font-extrabold text-white select-none"
            style={{
                width: size,
                height: size,
                borderRadius: size / 4,
                fontSize: size * 0.45,
                background: COLORS[Math.max(i, 0) % COLORS.length],
            }}
        >
            {workspaces[i]?.initials}
        </span>
    );
}
