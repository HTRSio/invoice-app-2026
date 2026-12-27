<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import AppButton from '@/components/AppButton.vue';
import FormDrawer from '@/components/FormDrawer.vue';
import InvoiceDetails from '@/components/InvoiceDetails.vue';
import InvoiceFields from '@/components/InvoiceFields.vue';
import { drawerVisit } from '@/lib/form';
import type { Invoice, InvoiceInput } from '@/types/invoice';

const { invoice } = defineProps<{
    invoice: Invoice;
}>();

const form = useForm<InvoiceInput>({
    description: invoice.description,
    issued_on: invoice.issued_on ?? '',
    payment_terms: invoice.payment_terms,
    client_name: invoice.client_name,
    client_email: invoice.client_email,
    sender_address: { ...invoice.sender_address },
    client_address: { ...invoice.client_address },
    items: invoice.items.map(({ name, quantity, price }) => ({
        name,
        quantity: isBlank(quantity) ? '' : quantity,
        price: isBlank(price) ? '' : Number(price).toFixed(2),
    })),
});

// A number left blank in a draft is stored as 0, and must be asked for again before the invoice is sent...
function isBlank(amount: number | string): boolean {
    return invoice.status === 'draft' && Number(amount) === 0;
}
</script>

<template>
    <FormDrawer
        :close-href="`/invoices/${invoice.number}`"
        @submit="form.put(`/invoices/${invoice.number}`, drawerVisit)"
    >
        <template #background><InvoiceDetails :invoice="invoice" /></template>
        <template #title>Edit <span class="text-steel">#</span>{{ invoice.number }}</template>

        <InvoiceFields :form="form" />

        <template #buttons>
            <AppButton :href="`/invoices/${invoice.number}`" view-transition>Cancel</AppButton>
            <AppButton variant="primary" type="submit" :disabled="form.processing">Save Changes</AppButton>
        </template>
    </FormDrawer>
</template>
