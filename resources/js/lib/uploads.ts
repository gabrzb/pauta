/** The largest attachment, as the server checks it: 25 MB. */
export const MAX_SIZE = 25 * 1024 * 1024;

/** "1,8 MB", "96 KB". */
export const formatSize = (bytes: number) =>
    bytes >= 1024 * 1024
        ? `${(bytes / 1024 / 1024).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} MB`
        : `${Math.max(1, Math.round(bytes / 1024))} KB`;

const xsrf = () => decodeURIComponent(document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/)?.[1] ?? '');

interface Signed {
    id: number;
    url: string;
    method: string;
    headers: Record<string, string[]>;
}

/**
 * Sends file straight to the bucket: the server registers it and signs the URL, then the
 * browser PUTs the bytes. Resolves to the attachment's ID, or rejects with the message to show.
 */
export async function upload(ws: string, convId: string, file: File, onProgress: (pct: number) => void) {
    const res = await fetch(`/w/${ws}/uploads`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() },
        body: JSON.stringify({
            conversation_id: Number(convId),
            name: file.name,
            size: file.size,
            mime: file.type || 'application/octet-stream',
        }),
    });
    if (!res.ok) {
        const body = (await res.json().catch(() => ({}))) as {
            errors?: Record<string, string | string[]>;
            message?: string;
        };
        const first = Object.values(body.errors ?? {})[0];
        throw new Error(
            (Array.isArray(first) ? first[0] : first) ?? body.message ?? 'Não foi possível enviar o arquivo.',
        );
    }
    const signed = (await res.json()) as Signed;

    await new Promise<void>((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open(signed.method, signed.url);
        const headers = Object.entries(signed.headers ?? {}).filter(([name]) => name.toLowerCase() !== 'host');
        for (const [name, values] of headers) xhr.setRequestHeader(name, values.join(', '));
        if (!headers.some(([name]) => name.toLowerCase() === 'content-type'))
            xhr.setRequestHeader('Content-Type', file.type || 'application/octet-stream');
        xhr.upload.onprogress = (e) => e.lengthComputable && onProgress(Math.round((e.loaded / e.total) * 100));
        xhr.onload = () =>
            xhr.status < 300 ? resolve() : reject(new Error('O envio do arquivo falhou. Tente de novo.'));
        xhr.onerror = () => reject(new Error('O envio do arquivo falhou. Tente de novo.'));
        xhr.send(file);
    });

    return String(signed.id);
}
