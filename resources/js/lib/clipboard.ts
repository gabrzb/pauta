import { toast } from 'sonner';
import { t } from '@/lang';

export const copy = (text: string, done: string) =>
    void Promise.resolve(navigator.clipboard?.writeText(text) ?? Promise.reject()).then(
        () => toast(done),
        () => toast.error(t.common.copyFailed),
    );
