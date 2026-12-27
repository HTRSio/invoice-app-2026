<script setup lang="ts">
import InvoiceList from '@/components/InvoiceList.vue';
import type { InvoiceStatus, InvoiceSummary } from '@/types/invoice';

defineProps<{
    invoices: InvoiceSummary[];
    statuses: InvoiceStatus[];
}>();
</script>

<template>
    <InvoiceList :invoices="invoices" :statuses="statuses" />
</template>
