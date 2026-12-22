import { Security, type SecurityMethods } from '@/components/security';

export default function Page({ security }: { security: SecurityMethods }) {
    return (
        <div className="p-4 md:max-w-2xl md:p-8">
            <h1 className="pb-5 text-xl font-bold md:text-[22px]">Segurança</h1>
            <Security security={security} />
        </div>
    );
}
