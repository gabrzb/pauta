import type en from '../en/security';

const messages: typeof en = {
    emailOffRisk:
        'Com o e-mail desligado, quem perde o celular, a chave e os códigos de recuperação não consegue mais entrar na conta.',
    emailOnTitle: 'Ligar código por e-mail',
    emailOnDesc: 'Você vai poder receber no seu e-mail o código para entrar.',
    on: 'Ligar',
    off: 'Desligar',
    emailOffTitle: 'Desligar código por e-mail',
    appOnTitle: 'Ligar aplicativo autenticador',
    appOnDesc: 'Tenha em mãos o celular com o aplicativo, como Google Authenticator ou Microsoft Authenticator.',
    appOffTitle: 'Desligar aplicativo autenticador',
    appOffDesc: 'Os códigos do aplicativo param de funcionar. Para voltar a usar, será preciso ler um novo QR code.',
    createCodes: 'Gerar códigos de recuperação',
    createCodesDesc: 'Você recebe 8 códigos novos, e os que você tinha param de funcionar.',
    codesLeft: (n: number) => (n === 1 ? 'Resta 1 código de recuperação.' : `Restam ${n} códigos de recuperação.`),
    keepCodes: 'Guarde seus códigos de recuperação',
    keepCodesDesc:
        'Se você perder o celular, cada um serve para entrar uma vez. Eles só aparecem agora: guarde fora do celular.',
    recoveryCodes: 'Códigos de recuperação',
    copyCodes: 'Copiar códigos',
    codesKept: 'Já guardei os códigos',
    createKey: 'Gerar chave',
    createKeyDesc: 'A chave serve para entrar quantas vezes você precisar. Ela aparece uma única vez.',
    createAnotherKey: 'Gerar outra chave',
    createAnotherKeyDesc: 'A chave atual para de funcionar. A nova aparece uma única vez.',
    keyOffTitle: 'Desligar chave gerada',
    keyOffDesc: 'A chave atual para de funcionar.',
    lastOne: (desc: string) => `${desc} Para desligar, ligue outra forma antes.`,
    heading: 'Confirmação ao entrar',
    intro: 'Além da senha, pedimos uma destas formas: em toda entrada para quem administra, e só em dispositivo novo para os demais. Ligue quantas quiser e escolha qual usar na hora de entrar; pelo menos uma fica ligada.',
    emailDesc: 'Um código de 6 dígitos enviado para o seu e-mail.',
    app: 'Aplicativo autenticador',
    appDesc: 'Um código de 6 dígitos que o aplicativo mostra no celular.',
    generatedKey: 'Chave gerada',
    generatedKeyDesc: 'Uma chave que você guarda e digita ao entrar.',
    createAnother: 'Gerar outra',
    currentPassword: 'Sua senha atual',
    scanTitle: 'Leia o QR code no aplicativo',
    scanDesc:
        'No aplicativo autenticador, adicione uma conta e aponte a câmera para o código. Depois digite os 6 dígitos que ele mostrar.',
    qrCode: 'QR code do aplicativo autenticador',
    typeCode: 'Ou digite este código no aplicativo',
    keepKeyDesc:
        'Ela só aparece agora. Guarde num gerenciador de senhas ou anote num lugar seguro. Se perder, gere outra.',
};

export default messages;
