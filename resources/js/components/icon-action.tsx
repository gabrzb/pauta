import type { ReactNode } from 'react';
import { X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { t } from '@/lang';

export function IconAction({ label, onClick, children }: { label: string; onClick?: () => void; children: ReactNode }) {
    return (
        <Tooltip>
            <TooltipTrigger render={<Button variant="ghost" size="icon-sm" aria-label={label} onClick={onClick} />}>
                {children}
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    );
}

export function CloseButton({ onClick, label = t.workspace.closePanel }: { onClick: () => void; label?: string }) {
    return (
        <Button variant="ghost" size="icon-sm" aria-label={label} onClick={onClick}>
            <X />
        </Button>
    );
}
