import type en from '../en/search';

const messages: typeof en = {
    anyDate: 'Cualquier fecha',
    last7: 'Últimos 7 días',
    last30: 'Últimos 30 días',
    everything: 'Todo',
    anyone: 'Cualquier persona',
    anywhere: 'Cualquier lugar',
    placeholder: 'Buscar mensajes, archivos, canales y personas',
    filters: 'Filtros',
    from: 'De',
    in: 'En',
    date: 'Fecha',
    type: 'Tipo',
    nothing: (q: string) =>
        q
            ? `No se encontró nada para “${q}”. Prueba otro término o quita filtros.`
            : 'No se encontró nada. Prueba otro término o quita filtros.',
    messagesCount: (n: number) => `Mensajes · ${n}`,
    filesCount: (n: number) => `Archivos · ${n}`,
    code: '[código]',
    archived: 'archivado',
    navigate: 'navegar',
    open: 'abrir',
    filterKey: 'filtros',
    closeKey: 'cerrar',
};

export default messages;
