import type en from '../en/files';

const messages: typeof en = {
    share: 'Compartir',
    zoomOut: 'Alejar',
    zoomIn: 'Acercar',
    download: 'Descargar',
    zoomed: (percent: number) => `1 de 1 · ${percent}%`,
    openNamed: (name: string) => `Abrir ${name}`,
    shareNamed: (name: string) => `Compartir ${name}`,
    downloadNamed: (name: string) => `Descargar ${name}`,
    refused: 'No se pudo enviar el archivo.',
    failed: 'El envío del archivo falló. Inténtalo de nuevo.',
    shared: (n: number) => (n === 1 ? '1 archivo compartido' : `${n} archivos compartidos`),
    filter: 'Filtrar archivos',
    filterByName: 'Filtrar por nombre',
    none: 'Ningún archivo',
    noneFor: (q: string) => `Ningún nombre contiene “${q}”.`,
    noneHelp: 'Los archivos enviados en las conversaciones aparecen aquí.',
};

export default messages;
