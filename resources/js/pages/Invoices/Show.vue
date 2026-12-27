<script setup lang="ts">
import InvoiceDetails from '@/components/InvoiceDetails.vue';
import type { Invoice } from '@/types/invoice';

defineProps<{
    invoice: Invoice;
}>();
</script>

<template>
    <InvoiceDetails :invoice="invoice" />
</template>
