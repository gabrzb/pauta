import { defineConfig } from 'mygo-cli';

export default defineConfig({
    name: 'Pauta',
    identifier: 'app.pauta.client',
    version: '0.1.0',
    devUrl: 'http://localhost:5174',
    devCommand: 'npx vp dev',
    buildCommand: 'npx vp build',
    frontendDist: 'dist',
    bindings: 'src/mygo.ts',
    out: 'build',
    ios: {
        // The system's file picker offers the camera, and iOS ends an app that doesn't say why.
        infoPlist: {
            NSCameraUsageDescription: 'Para tirar fotos e gravar vídeos e enviar nas conversas.',
            NSMicrophoneUsageDescription: 'Para gravar vídeos com som e enviar nas conversas.',
        },
    },
});
