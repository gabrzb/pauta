import type { ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';

/** A dialog with one form; it closes by unmounting, so it always opens empty. */
export function FormDialog(props: {
    title: string;
    description: ReactNode;
    action: string;
    processing: boolean;
    onSubmit: () => void;
    onClose: () => void;
    children: ReactNode;
}) {
    return (
        <Dialog open onOpenChange={(open) => !open && props.onClose()}>
            <DialogContent>
                <form
                    className="space-y-4"
                    noValidate
                    onSubmit={(e) => {
                        e.preventDefault();
                        props.onSubmit();
                    }}
                >
                    <DialogHeader>
                        <DialogTitle>{props.title}</DialogTitle>
                        <DialogDescription>{props.description}</DialogDescription>
                    </DialogHeader>
                    {props.children}
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={props.onClose}>
                            Cancelar
                        </Button>
                        <Button type="submit" disabled={props.processing}>
                            {props.action}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
