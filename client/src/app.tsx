import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { Chat } from './chat';
import { Screen, reason } from './form';
import { Confirm, Connect, Password } from './login';
import { Server, events, type Info } from './mygo';

type Stage = 'opening' | 'connect' | 'password' | 'confirm' | 'chat';

export function App() {
    const [stage, setStage] = useState<Stage>('opening');
    const [address, setAddress] = useState('');
    const [info, setInfo] = useState<Info>();
    const [methods, setMethods] = useState<string[]>([]);
    const [error, setError] = useState<string>();

    const open = async () => {
        setError(undefined);
        try {
            const status = await Server.status();
            setAddress(status.address);
            if (!status.address) return setStage('connect');
            setInfo(await Server.info());
            setStage(status.loggedIn ? 'chat' : 'password');
        } catch (err) {
            setError(reason(err));
        }
    };
    useEffect(() => {
        void open();
        return events.signedOut.on(() => setStage('password'));
    }, []);

    if (error)
        return (
            <Screen title="Sem contato com o servidor" sub={error}>
                <Button className="h-10 w-full" onClick={open}>
                    Tentar de novo
                </Button>
                <Button
                    variant="ghost"
                    className="h-10 w-full"
                    onClick={() => {
                        setError(undefined);
                        setStage('connect');
                    }}
                >
                    Trocar de servidor
                </Button>
            </Screen>
        );
    if (stage === 'opening') return null;
    if (stage === 'connect' || !info)
        return (
            <Connect
                address={address}
                onDone={(found) => {
                    setInfo(found);
                    void open();
                }}
            />
        );
    if (stage === 'password')
        return (
            <Password
                name={info.name}
                onChange={() => setStage('connect')}
                onDone={(next) => {
                    setMethods(next);
                    setStage(next.length ? 'confirm' : 'chat');
                }}
            />
        );
    if (stage === 'confirm')
        return <Confirm methods={methods} onBack={() => setStage('password')} onDone={() => setStage('chat')} />;
    return <Chat info={info} onLogout={() => void Server.logout().then(() => setStage('password'))} />;
}
