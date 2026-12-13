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
    return (
        <div className="flex min-h-dvh items-center justify-center bg-background px-6">
            <main className="flex items-center gap-4 text-muted-foreground">
                <span className="border-r pr-4 text-lg font-semibold text-foreground">{error.status}</span>
                <p>{MESSAGES[error.status] ?? error.message}</p>
            </main>
        </div>
    );
}
