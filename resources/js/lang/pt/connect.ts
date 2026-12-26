import type en from '../en/connect';

const messages: typeof en = {
    failed: 'Sem contato com o servidor',
    failedHelp: 'Confira sua conexão e tente de novo.',
    title: 'Conecte ao servidor da sua empresa',
    help: 'É o mesmo endereço que você abre no navegador para usar o Pauta.',
    address: 'Endereço do servidor',
    example: 'chat.empresa.com.br',
    connect: 'Conectar',
    again: 'Tentar de novo',
    error: 'Algo deu errado. Tente de novo.',
    unreachable: 'Não foi possível falar com o servidor. Confira o endereço e sua conexão.',
    notPauta: 'Não há um servidor do Pauta neste endereço.',
    invalid: 'Digite o endereço do servidor, como chat.empresa.com.br.',
    https: 'O endereço precisa começar com https://.',
};

export default messages;
