import type { AuthUser } from '@/types';

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: { user: AuthUser | null };
        };
        flashDataType: {
            toast?: string;
            error?: string;
        };
    }
}
