<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import AppButton from '@/components/AppButton.vue';
import FormDrawer from '@/components/FormDrawer.vue';
import InvoiceFields from '@/components/InvoiceFields.vue';
import InvoiceList from '@/components/InvoiceList.vue';
import { drawerVisit } from '@/lib/form';
import type { InvoiceInput, InvoiceStatus, InvoiceSummary } from '@/types/invoice';

const { today, statuses } = defineProps<{
    invoices: InvoiceSummary[];
    statuses: InvoiceStatus[];
    today: string;
}>();

const filter = new URLSearchParams(statuses.map((status) => ['status[]', status])).toString();
const listUrl = filter ? `/invoices?${filter}` : '/invoices';

const form = useForm<InvoiceInput>({
    description: '',
    issued_on: today,
    payment_terms: 30,
    client_name: '',
    client_email: '',
    sender_address: { street: '', city: '', post_code: '', country: '' },
    client_address: { street: '', city: '', post_code: '', country: '' },
    items: [],
});
</script>

<template>
    <FormDrawer :close-href="listUrl" @submit="form.post('/invoices', drawerVisit)">
        <template #background><InvoiceList :invoices="invoices" :statuses="statuses" /></template>
        <template #title>New Invoice</template>

        <InvoiceFields :form="form" />

        <template #buttons>
            <AppButton :href="listUrl" view-transition class="mr-auto max-md:px-4">Discard</AppButton>
            <AppButton
                variant="dark"
                type="button"
                class="max-md:px-4"
                :disabled="form.processing"
                @click="form.post('/drafts', drawerVisit)"
            >
                Save as Draft
            </AppButton>
            <AppButton variant="primary" type="submit" class="max-md:px-4" :disabled="form.processing">
                Save &amp; Send
            </AppButton>
        </template>
    </FormDrawer>
</template>
