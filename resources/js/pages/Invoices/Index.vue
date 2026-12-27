<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import emptyIllustration from '@/assets/illustration-empty.svg';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatMoney } from '@/lib/format';
import type { InvoiceStatus, InvoiceSummary } from '@/types/invoice';

const props = defineProps<{
    invoices: InvoiceSummary[];
    statuses: InvoiceStatus[];
}>();

const allStatuses: InvoiceStatus[] = ['draft', 'pending', 'paid'];
const alternatives = new Intl.ListFormat('en-GB', { type: 'disjunction' });

const selected = ref([...props.statuses]);

const summary = computed(() => {
    const count = props.invoices.length;
    const kind = alternatives.format(allStatuses.filter((status) => props.statuses.includes(status)));

    if (count === 0) {
        return kind ? `No ${kind} invoices` : 'No invoices';
    }

    return count === 1 ? `There is 1 ${kind || 'total'} invoice` : `There are ${count} ${kind || 'total'} invoices`;
});

function applyFilter() {
    router.get('/invoices', { status: selected.value }, { preserveState: true, preserveScroll: true, replace: true });
}
</script>

<template>
    <main class="mx-auto min-h-screen max-w-3xl px-6 py-12 text-slate-900">
        <header class="flex flex-wrap items-center justify-between gap-6">
            <div>
                <h1 class="text-3xl font-semibold">Invoices</h1>
                <p class="mt-1 text-sm text-slate-600" aria-live="polite">{{ summary }}</p>
            </div>

            <fieldset class="flex flex-wrap items-center gap-4 text-sm">
                <legend class="float-left mr-4 font-semibold">Filter by status</legend>
                <label v-for="status in allStatuses" :key="status" class="flex items-center gap-2 capitalize">
                    <input v-model="selected" type="checkbox" :value="status" @change="applyFilter" />
                    {{ status }}
                </label>
            </fieldset>

            <Link
                href="/invoices/create"
                class="rounded-full bg-violet-600 px-6 py-4 text-sm font-semibold text-white hover:bg-violet-700"
            >
                New Invoice
            </Link>
        </header>

        <ul v-if="invoices.length > 0" class="mt-10 flex flex-col gap-4">
            <li v-for="invoice in invoices" :key="invoice.number">
                <Link
                    :href="`/invoices/${invoice.number}`"
                    class="grid grid-cols-2 items-center gap-3 rounded-lg border border-slate-200 p-5 text-sm hover:border-slate-500 sm:grid-cols-[4.5rem_7.5rem_1fr_6rem_6rem]"
                >
                    <span class="font-semibold"><span class="text-slate-500">#</span>{{ invoice.number }}</span>
                    <span class="text-slate-600 max-sm:text-right">
                        {{ invoice.due_on ? `Due ${formatDate(invoice.due_on)}` : 'No due date' }}
                    </span>
                    <span class="text-slate-600 max-sm:col-span-2">{{ invoice.client_name }}</span>
                    <span class="text-base font-semibold sm:text-right">{{ formatMoney(invoice.total) }}</span>
                    <StatusBadge :status="invoice.status" class="max-sm:justify-self-end" />
                </Link>
            </li>
        </ul>

        <section v-else class="mt-24 flex flex-col items-center text-center">
            <img :src="emptyIllustration" alt="" class="w-60" />
            <h2 class="mt-12 text-2xl font-semibold">There is nothing here</h2>
            <p class="mt-4 text-sm text-slate-600">
                <template v-if="statuses.length > 0">No invoice matches this filter.</template>
                <template v-else>Create an invoice by clicking the <b>New Invoice</b> button and get started</template>
            </p>
        </section>
    </main>
</template>
