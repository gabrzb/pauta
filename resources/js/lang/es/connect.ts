import type en from '../en/connect';

const messages: typeof en = {
    failed: 'Sin contacto con el servidor',
    failedHelp: 'Revisa tu conexión e inténtalo de nuevo.',
    title: 'Conéctate al servidor de tu empresa',
    help: 'Es la misma dirección que abres en el navegador para usar Pauta.',
    address: 'Dirección del servidor',
    example: 'chat.empresa.com',
    connect: 'Conectar',
    again: 'Intentar de nuevo',
    error: 'Algo salió mal. Inténtalo de nuevo.',
    unreachable: 'No se pudo hablar con el servidor. Revisa la dirección y tu conexión.',
    notPauta: 'No hay un servidor de Pauta en esta dirección.',
    invalid: 'Escribe la dirección del servidor, como chat.empresa.com.',
    https: 'La dirección tiene que empezar con https://.',
};

export default messages;
