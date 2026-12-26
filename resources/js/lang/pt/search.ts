import type en from '../en/search';

const messages: typeof en = {
    anyDate: 'Qualquer data',
    last7: 'Últimos 7 dias',
    last30: 'Últimos 30 dias',
    everything: 'Tudo',
    anyone: 'Qualquer pessoa',
    anywhere: 'Qualquer lugar',
    placeholder: 'Buscar mensagens, arquivos, canais e pessoas',
    filters: 'Filtros',
    from: 'De',
    in: 'Em',
    date: 'Data',
    type: 'Tipo',
    nothing: (q: string) =>
        q
            ? `Nada encontrado para “${q}”. Tente outro termo ou remova filtros.`
            : 'Nada encontrado. Tente outro termo ou remova filtros.',
    messagesCount: (n: number) => `Mensagens · ${n}`,
    filesCount: (n: number) => `Arquivos · ${n}`,
    code: '[código]',
    archived: 'arquivado',
    navigate: 'navegar',
    open: 'abrir',
    filterKey: 'filtros',
    closeKey: 'fechar',
};

export default messages;
