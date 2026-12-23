import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { Chat } from './chat';
import { Screen, reason } from './form';
import { Code, Confirm, Connect, CreatePassword, Password } from './login';
import { Server, events, type Info, type Login } from './mygo';

type Stage = 'opening' | 'connect' | 'password' | 'code' | 'create' | 'confirm' | 'chat';

export function App() {
    const [stage, setStage] = useState<Stage>('opening');
    const [address, setAddress] = useState('');
    const [info, setInfo] = useState<Info>();
    const [login, setLogin] = useState<Login>({ methods: [], newPasswordFor: '' });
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

    const proceed = (next: Login) => {
        setLogin(next);
        setStage(next.newPasswordFor ? 'create' : next.methods?.length ? 'confirm' : 'chat');
    };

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
                onCode={() => setStage('code')}
                onDone={proceed}
            />
        );
    if (stage === 'code') return <Code onBack={() => setStage('password')} onDone={proceed} />;
    if (stage === 'create')
        return <CreatePassword email={login.newPasswordFor} onBack={() => setStage('password')} onDone={proceed} />;
    if (stage === 'confirm')
        return <Confirm methods={login.methods} onBack={() => setStage('password')} onDone={() => setStage('chat')} />;
    return <Chat info={info} onLogout={() => void Server.logout().then(() => setStage('password'))} />;
}
