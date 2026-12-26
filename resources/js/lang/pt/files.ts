import type en from '../en/files';

const messages: typeof en = {
    share: 'Compartilhar',
    zoomOut: 'Diminuir zoom',
    zoomIn: 'Aumentar zoom',
    download: 'Baixar',
    zoomed: (percent: number) => `1 de 1 · ${percent}%`,
    openNamed: (name: string) => `Abrir ${name}`,
    shareNamed: (name: string) => `Compartilhar ${name}`,
    downloadNamed: (name: string) => `Baixar ${name}`,
    refused: 'Não foi possível enviar o arquivo.',
    failed: 'O envio do arquivo falhou. Tente de novo.',
    shared: (n: number) => (n === 1 ? '1 arquivo compartilhado' : `${n} arquivos compartilhados`),
    filter: 'Filtrar arquivos',
    filterByName: 'Filtrar por nome',
    none: 'Nenhum arquivo',
    noneFor: (q: string) => `Nenhum nome contém “${q}”.`,
    noneHelp: 'Os arquivos enviados nas conversas aparecem aqui.',
};

export default messages;
