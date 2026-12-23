import Echo from 'laravel-echo';
import Pusher from 'pusher-js';
import { Server, type Realtime } from './mygo';

export type Live = Echo<'reverb'>;

export function connect({ key, url }: Realtime): Live {
    const { hostname, port, protocol } = new URL(url);
    const secure = protocol === 'https:';
    return new Echo({
        broadcaster: 'reverb',
        Pusher,
        namespace: false,
        key,
        wsHost: hostname,
        wsPort: Number(port || 80),
        wssPort: Number(port || 443),
        forceTLS: secure,
        enabledTransports: [secure ? 'wss' : 'ws'],
        // Go asks the server, as only it holds the token.
        authorizer: (channel: { name: string }) => ({
            authorize: (socketId: string, done: (error: Error | null, grant: { auth: string } | null) => void) => {
                Server.authorize(socketId, channel.name).then(
                    (grant) => done(null, grant),
                    (err: Error) => done(err, null),
                );
            },
        }),
    });
}
