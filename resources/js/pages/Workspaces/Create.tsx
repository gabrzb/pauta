import { useState } from 'react';
import { router } from '@inertiajs/react';
import { AnimatePresence, motion } from 'motion/react';
import { ArrowLeft, Hash } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { fast } from '@/components/chat';
import { AuthLayout, Field } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';

export default function Create() {
    const [step, setStep] = useState(0);
    const [name, setName] = useState('');
    const [channels, setChannels] = useState(['geral', 'projetos', 'random']);
    const [emails, setEmails] = useState('');
    const [code, setCode] = useState('');
    const slug = name
        .toLowerCase()
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-|-$/g, '');
    const titles = [
        'Qual é o nome da sua equipe ou empresa?',
        'Em que vocês estão trabalhando?',
        'Quem mais trabalha com você?',
    ];
    return (
        <AuthLayout aside={false} title={titles[step]} sub={<span>Passo {step + 1} de 3</span>}>
            <div className="flex gap-1" aria-hidden>
                {[0, 1, 2].map((i) => (
                    <span
                        key={i}
                        className={cn(
                            'h-1 flex-1 rounded transition-colors duration-200',
                            i <= step ? 'bg-primary' : 'bg-border',
                        )}
                    />
                ))}
            </div>
            <AnimatePresence mode="wait">
                {/* shortcut: creating the workspace arrives in Task 3; the last step doesn't submit yet */}
                <motion.form
                    key={step}
                    initial={{ opacity: 0, x: 12 }}
                    animate={{ opacity: 1, x: 0 }}
                    exit={{ opacity: 0, x: -12 }}
                    transition={fast}
                    className="space-y-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        if (step < 2) setStep(step + 1);
                    }}
                >
                    {step === 0 && (
                        <>
                            <Field
                                id="ws"
                                label="Nome do workspace"
                                autoFocus
                                placeholder="Ex.: Atlas Logística"
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                            />
                            {slug && (
                                <p className="text-xs text-muted-foreground">
                                    Endereço: <span className="font-mono text-foreground">pauta.app/{slug}</span>
                                </p>
                            )}
                            <Button type="submit" className="h-10 w-full" disabled={name.trim().length < 2}>
                                Continuar
                            </Button>
                            <div className="space-y-2 border-t pt-4">
                                <Label htmlFor="cod">Recebeu um convite?</Label>
                                <div className="flex gap-2">
                                    <Input
                                        id="cod"
                                        placeholder="Código, ex.: AT-7K2Q9"
                                        value={code}
                                        onChange={(e) => setCode(e.target.value.toUpperCase())}
                                    />
                                    <Button
                                        type="button"
                                        variant="outline"
                                        disabled={code.length < 5}
                                        onClick={() => router.visit(`/convite/${encodeURIComponent(code)}`)}
                                    >
                                        Entrar
                                    </Button>
                                </div>
                            </div>
                        </>
                    )}
                    {step === 1 && (
                        <>
                            <p className="text-muted-foreground">
                                Criamos um canal para cada assunto. Dá para mudar depois.
                            </p>
                            {channels.map((c, i) => (
                                <div key={i} className="relative">
                                    <Hash className="absolute top-2.5 left-2.5 size-4 text-muted-foreground" />
                                    <Input
                                        aria-label={`Canal ${i + 1}`}
                                        className="h-9.5 pl-8"
                                        value={c}
                                        onChange={(e) =>
                                            setChannels(
                                                channels.map((x, k) =>
                                                    k === i ? e.target.value.toLowerCase().replace(/\s/g, '-') : x,
                                                ),
                                            )
                                        }
                                    />
                                </div>
                            ))}
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => setChannels([...channels, ''])}
                            >
                                + Adicionar canal
                            </Button>
                            <Button type="submit" className="h-10 w-full">
                                Continuar
                            </Button>
                        </>
                    )}
                    {step === 2 && (
                        <>
                            <Field
                                id="inv"
                                label="E-mails, separados por vírgula"
                                placeholder="carla@empresa.com.br, tiago@empresa.com.br"
                                value={emails}
                                onChange={(e) => setEmails(e.target.value)}
                            />
                            <Button type="submit" className="h-10 w-full">
                                {emails.trim() ? 'Enviar convites e abrir' : 'Abrir workspace'}
                            </Button>
                        </>
                    )}
                </motion.form>
            </AnimatePresence>
            {step > 0 && (
                <button
                    onClick={() => setStep(step - 1)}
                    className="flex items-center gap-1 text-muted-foreground hover:text-foreground"
                >
                    <ArrowLeft className="size-4" />
                    Voltar
                </button>
            )}
        </AuthLayout>
    );
}
