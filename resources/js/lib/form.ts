import type { VisitOptions } from '@inertiajs/core';
import { nextTick } from 'vue';

export const drawerVisit: Pick<VisitOptions, 'preserveScroll' | 'viewTransition' | 'onError'> = {
    preserveScroll: 'errors',
    viewTransition: true,
    onError: async () => {
        await nextTick();
        document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
    },
};
