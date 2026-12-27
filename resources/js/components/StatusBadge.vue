<script setup lang="ts">
import type { InvoiceStatus } from '@/types/invoice';

defineProps<{
    status: InvoiceStatus;
}>();

const colors: Record<InvoiceStatus, string> = {
    draft: 'bg-draft/6 text-draft',
    pending: 'bg-pending/6 text-pending',
    paid: 'bg-paid/6 text-paid',
};
</script>

<template>
    <span
        class="inline-flex h-10 w-26 items-center justify-center gap-2 rounded-md text-heading-sm capitalize"
        :class="colors[status]"
    >
        <span class="size-2 rounded-full bg-current" />
        {{ status }}
    </span>
</template>
