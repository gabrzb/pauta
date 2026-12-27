import type en from '../en/security';

const messages: typeof en = {
    emailOffRisk:
        'Con el correo desactivado, quien pierde el celular, la clave y los códigos de recuperación ya no puede entrar en la cuenta.',
    emailOnTitle: 'Activar códigos por correo',
    emailOnDesc: 'Podrás recibir en tu correo el código para entrar.',
    on: 'Activar',
    off: 'Desactivar',
    emailOffTitle: 'Desactivar códigos por correo',
    appOnTitle: 'Activar la aplicación de autenticación',
    appOnDesc: 'Ten a mano el celular con la aplicación, como Google Authenticator o Microsoft Authenticator.',
    appOffTitle: 'Desactivar la aplicación de autenticación',
    appOffDesc:
        'Los códigos de la aplicación dejan de funcionar. Para volver a usarla, habrá que leer un nuevo código QR.',
    createCodes: 'Generar códigos de recuperación',
    createCodesDesc: 'Recibes 8 códigos nuevos, y los que tenías dejan de funcionar.',
    codesLeft: (n: number) =>
        n === 1 ? 'Te queda 1 código de recuperación.' : `Te quedan ${n} códigos de recuperación.`,
    keepCodes: 'Guarda tus códigos de recuperación',
    keepCodesDesc:
        'Si pierdes el celular, cada uno sirve para entrar una vez. Solo aparecen ahora: guárdalos fuera del celular.',
    recoveryCodes: 'Códigos de recuperación',
    copyCodes: 'Copiar códigos',
    codesKept: 'Ya guardé los códigos',
    createKey: 'Generar clave',
    createKeyDesc: 'La clave sirve para entrar cuantas veces necesites. Aparece una sola vez.',
    createAnotherKey: 'Generar otra clave',
    createAnotherKeyDesc: 'La clave actual deja de funcionar. La nueva aparece una sola vez.',
    keyOffTitle: 'Desactivar la clave generada',
    keyOffDesc: 'La clave actual deja de funcionar.',
    lastOne: (desc: string) => `${desc} Para desactivarla, activa otra forma antes.`,
    heading: 'Confirmación al entrar',
    intro: 'Además de la contraseña, pedimos una de estas formas: en cada entrada para quien administra, y solo en dispositivos nuevos para los demás. Activa las que quieras y elige cuál usar al entrar; al menos una queda activa.',
    emailDesc: 'Un código de 6 dígitos enviado a tu correo.',
    app: 'Aplicación de autenticación',
    appDesc: 'Un código de 6 dígitos que la aplicación muestra en el celular.',
    generatedKey: 'Clave generada',
    generatedKeyDesc: 'Una clave que guardas y escribes al entrar.',
    createAnother: 'Generar otra',
    currentPassword: 'Tu contraseña actual',
    scanTitle: 'Lee el código QR en la aplicación',
    scanDesc:
        'En la aplicación de autenticación, agrega una cuenta y apunta la cámara al código. Después escribe los 6 dígitos que muestre.',
    qrCode: 'Código QR de la aplicación de autenticación',
    typeCode: 'O escribe este código en la aplicación',
    keepKeyDesc:
        'Solo aparece ahora. Guárdala en un gestor de contraseñas o anótala en un lugar seguro. Si la pierdes, genera otra.',
};

export default messages;
