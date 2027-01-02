import type { ReactNode } from 'react';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { t } from '@/lang';

export function ConfirmDialog(props: {
    open: boolean;
    title: string;
    description: string;
    action: ReactNode;
    disabled?: boolean;
    onConfirm: () => void;
    onClose: () => void;
    children?: ReactNode;
}) {
    return (
        <AlertDialog open={props.open} onOpenChange={(open) => !open && props.onClose()}>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>{props.title}</AlertDialogTitle>
                    <AlertDialogDescription>{props.description}</AlertDialogDescription>
                </AlertDialogHeader>
                {props.children}
                <AlertDialogFooter>
                    <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                    <AlertDialogAction variant="destructive" disabled={props.disabled} onClick={props.onConfirm}>
                        {props.action}
                    </AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}
