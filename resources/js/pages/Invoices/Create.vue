<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import AppButton from '@/components/AppButton.vue';
import InvoiceFields from '@/components/InvoiceFields.vue';
import { keepPlaceOnErrors } from '@/lib/form';
import type { InvoiceInput } from '@/types/invoice';

const { today } = defineProps<{
    today: string;
}>();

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
    <main class="mx-auto min-h-screen max-w-3xl px-6 py-12 text-slate-900">
        <h1 class="text-2xl font-semibold">New Invoice</h1>

        <form novalidate class="mt-10" @submit.prevent="form.post('/invoices', keepPlaceOnErrors)">
            <InvoiceFields :form="form" />

            <div class="mt-10 flex flex-wrap items-center gap-2">
                <Link href="/invoices" class="mr-auto rounded-full bg-slate-100 px-6 py-4 text-sm font-semibold">
                    Discard
                </Link>
                <AppButton type="button" :disabled="form.processing" @click="form.post('/drafts', keepPlaceOnErrors)">
                    Save as Draft
                </AppButton>
                <AppButton variant="primary" type="submit" :disabled="form.processing">Save &amp; Send</AppButton>
            </div>
        </form>
    </main>
</template>
