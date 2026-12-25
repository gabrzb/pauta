import { defineConfig } from 'mygo-cli';

const e2e = process.env.GOFLAGS === '-tags=e2e';

export default defineConfig({
    name: 'Pauta',
    identifier: 'app.pauta.client',
    version: '0.2.0',
    license: 'Apache-2.0',
    devUrl: 'http://localhost:5174',
    devCommand: 'npx vp dev',
    buildCommand: 'npx vp build',
    frontendDist: 'dist',
    bindings: 'src/mygo.ts',
    out: 'build',
    android: {
        adaptiveIcon: { foreground: 'resources/icon-foreground.png', background: '#BE123C' },
        cleartextLocalhost: e2e,
        keystore: process.env.PAUTA_ANDROID_KEYSTORE,
        keyAlias: 'pauta',
    },
    ios: {
        distribution: 'unsigned',
        infoPlist: {
            NSCameraUsageDescription: 'Para tirar fotos e gravar vídeos e enviar nas conversas.',
            NSMicrophoneUsageDescription: 'Para gravar vídeos com som e enviar nas conversas.',
        },
    },
});
