import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import AppLayout from '@/layouts/AppLayout.vue';

void createInertiaApp({
    serverHead: true,
    layout: () => AppLayout,
    progress: {
        color: '#9277FF',
    },
});
