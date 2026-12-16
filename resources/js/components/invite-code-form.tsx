import { useState } from 'react';
import { router } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

/** Takes the code of an invite to its page. */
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
            <Label htmlFor="cod">Código do convite</Label>
            <div className="flex gap-2">
                <Input
                    id="cod"
                    placeholder="Ex.: AT-7K2Q9"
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
