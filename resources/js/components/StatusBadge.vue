<script setup lang="ts">
import type { InvoiceStatus } from '@/types/invoice';

defineProps<{
    status: InvoiceStatus;
}>();

const colors: Record<InvoiceStatus, string> = {
    draft: 'bg-slate-100 text-slate-700',
    pending: 'bg-orange-50 text-orange-700',
    paid: 'bg-emerald-50 text-emerald-700',
};
</script>

<template>
    <span
        class="inline-flex w-24 items-center justify-center gap-2 rounded-md py-2 text-sm font-semibold capitalize"
        :class="colors[status]"
    >
        <span class="size-2 rounded-full bg-current" />
        {{ status }}
    </span>
</template>
