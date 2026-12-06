import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import AppLayout from '@/layouts/AppLayout.vue';

void createInertiaApp({
    serverHead: true,
    // Logged-in users keep the sidebar even on an error page, so they can find their way back...
    layout: (name, page) => {
        if (name.startsWith('Auth/')) return undefined;
        if (name === 'Error' && !(page.props as { auth?: { user?: unknown } }).auth?.user) return undefined;
        return AppLayout;
    },
    progress: {
        color: '#2563c7',
    },
});
