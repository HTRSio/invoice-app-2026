<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import AppButton from '@/components/AppButton.vue';
import InvoiceFields from '@/components/InvoiceFields.vue';
import { keepPlaceOnErrors } from '@/lib/form';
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
    <main class="mx-auto min-h-screen max-w-3xl px-6 py-12 text-slate-900">
        <h1 class="text-2xl font-semibold">Edit <span class="text-slate-500">#</span>{{ invoice.number }}</h1>

        <form novalidate class="mt-10" @submit.prevent="form.put(`/invoices/${invoice.number}`, keepPlaceOnErrors)">
            <InvoiceFields :form="form" />

            <div class="mt-10 flex flex-wrap items-center justify-end gap-2">
                <Link
                    :href="`/invoices/${invoice.number}`"
                    class="rounded-full bg-slate-100 px-6 py-4 text-sm font-semibold"
                >
                    Cancel
                </Link>
                <AppButton variant="primary" type="submit" :disabled="form.processing">Save Changes</AppButton>
            </div>
        </form>
    </main>
</template>
