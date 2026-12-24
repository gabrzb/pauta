import { Lock } from 'lucide-react';
import { Logo } from '@/components/logo';
import { Button } from '@/components/ui/button';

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

const home = (
    <Button variant="outline" nativeButton={false} render={<a href="/home" />}>
        Voltar ao início
    </Button>
);

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-dvh flex-col bg-background">
            <header className="flex h-16 shrink-0 items-center border-b px-6 md:px-10">
                <Logo className="[&>svg]:w-26" />
            </header>
            {error.status === 403 ? (
                <main className="flex flex-1 flex-col items-center justify-center gap-2 px-6 text-center">
                    <Lock className="size-6 text-muted-foreground" aria-hidden />
                    <h1 className="font-semibold">Área restrita</h1>
                    <p className="mb-2 text-muted-foreground">{error.message}</p>
                    {home}
                </main>
            ) : (
                <main className="flex flex-1 flex-col items-center justify-center gap-5 px-6">
                    <div className="flex items-center gap-4 text-muted-foreground">
                        <span className="border-r pr-4 text-lg font-semibold text-foreground">{error.status}</span>
                        <p>{MESSAGES[error.status] ?? error.message}</p>
                    </div>
                    {home}
                </main>
            )}
        </div>
    );
}
