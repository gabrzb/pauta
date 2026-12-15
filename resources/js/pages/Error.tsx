import { Lock } from 'lucide-react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const MESSAGES: Record<number, string> = {
    404: 'Página não encontrada',
    419: 'A página expirou. Recarregue e tente de novo.',
    429: 'Muitas tentativas. Aguarde um pouco.',
    500: 'Algo deu errado do nosso lado.',
    503: 'Voltamos em instantes.',
};

export default function Error({ error }: Props) {
    if (error.status === 403)
        return (
            <div className="flex min-h-dvh items-center justify-center bg-background px-6">
                <main className="flex flex-col items-center gap-2 text-center">
                    <Lock className="size-6 text-muted-foreground" aria-hidden />
                    <h1 className="font-semibold">Área restrita</h1>
                    <p className="text-muted-foreground">{error.message}</p>
                </main>
            </div>
        );
    return (
        <div className="flex min-h-dvh items-center justify-center bg-background px-6">
            <main className="flex items-center gap-4 text-muted-foreground">
                <span className="border-r pr-4 text-lg font-semibold text-foreground">{error.status}</span>
                <p>{MESSAGES[error.status] ?? error.message}</p>
            </main>
        </div>
    );
}
