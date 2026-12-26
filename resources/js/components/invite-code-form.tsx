import { useState } from 'react';
import { router } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

export function InviteCodeForm() {
    const [code, setCode] = useState('');

    return (
        <form
            className="space-y-2"
            onSubmit={(e) => {
                e.preventDefault();
                router.visit(`/invite/${encodeURIComponent(code.trim())}`);
            }}
        >
            <Label htmlFor="invite-code">Código do convite</Label>
            <div className="flex gap-2">
                <Input
                    id="invite-code"
                    placeholder="Ex.: AT-7K2Q9MXR4T"
                    value={code}
                    onChange={(e) => setCode(e.target.value.toUpperCase())}
                />
                <Button type="submit" disabled={code.trim().length < 5}>
                    Entrar
                </Button>
            </div>
        </form>
    );
}
