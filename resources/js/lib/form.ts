import type { VisitOptions } from '@inertiajs/core';
import { nextTick } from 'vue';

export const keepPlaceOnErrors: Pick<VisitOptions, 'preserveScroll' | 'onError'> = {
    preserveScroll: 'errors',
    onError: async () => {
        await nextTick();
        document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
    },
};
