import { toast } from 'sonner';

export const copy = (text: string, done: string) =>
    void Promise.resolve(navigator.clipboard?.writeText(text) ?? Promise.reject()).then(
        () => toast(done),
        () => toast.error('Não foi possível copiar'),
    );
