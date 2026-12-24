import { Wordmark } from '@/components/wordmark';
import { isPauta, usePlatform } from '@/lib/platform';
import { cn } from '@/lib/utils';

export function Logo({ className }: { className?: string }) {
    const platform = usePlatform();
    const { name, logo } = platform;
    return (
        <span className={cn('flex min-w-0 items-center gap-2 text-lg font-bold', className)}>
            {isPauta(platform) ? (
                <Wordmark />
            ) : logo ? (
                <img src={logo} alt={name} className="h-8 max-w-full object-contain object-left" />
            ) : (
                <>
                    <span
                        className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary text-[15px] font-extrabold text-primary-foreground"
                        aria-hidden
                    >
                        {name.charAt(0).toUpperCase()}
                    </span>
                    <span className="truncate">{name}</span>
                </>
            )}
        </span>
    );
}
