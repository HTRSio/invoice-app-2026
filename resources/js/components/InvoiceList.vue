<script setup lang="ts">
import { Link, router, useForm } from '@inertiajs/vue3';
import { computed, ref, useTemplateRef } from 'vue';
import emptyIllustration from '@/assets/illustration-empty.svg';
import AppButton from '@/components/AppButton.vue';
import AppIcon from '@/components/AppIcon.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import DemoNotice from '@/components/DemoNotice.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import StatusFilter from '@/components/StatusFilter.vue';
import { formatDate, formatMoney } from '@/lib/format';
import type { InvoiceStatus, InvoiceSummary } from '@/types/invoice';

const props = defineProps<{
    invoices: InvoiceSummary[];
    statuses: InvoiceStatus[];
}>();

const allStatuses: InvoiceStatus[] = ['draft', 'pending', 'paid'];
const alternatives = new Intl.ListFormat('en-GB', { type: 'disjunction' });

const selected = ref([...props.statuses]);
const restoreDialog = useTemplateRef('restoreDialog');
const restoration = useForm({});

const summary = computed(() => {
    const count = props.invoices.length;
    const kind = alternatives.format(allStatuses.filter((status) => props.statuses.includes(status)));
    const short = [count || 'No', kind, count === 1 ? 'invoice' : 'invoices'].filter(Boolean).join(' ');

    if (count === 0) {
        return { short, long: short };
    }

    return {
        short,
        long: `There ${count === 1 ? 'is' : 'are'} ${kind ? short : short.replace(' ', ' total ')}`,
    };
});

function applyFilter(status: InvoiceStatus[]) {
    router.get('/invoices', { status }, { preserveState: true, preserveScroll: true, replace: true });
}

function restoreSamples() {
    restoration.post('/samples', { onSuccess: () => restoreDialog.value?.close() });
}
</script>

<template>
    <main
        class="mx-auto flex min-h-[calc(100dvh-5rem)] max-w-[826px] flex-col gap-8 px-6 py-8 md:gap-14 md:px-12 md:py-15 lg:min-h-dvh lg:max-w-[730px] lg:gap-16 lg:px-0 lg:py-19"
    >
        <header class="flex items-center gap-4 md:items-start md:gap-10">
            <div class="mr-auto flex flex-col md:gap-1">
                <h1 class="text-heading-md md:text-heading-lg">Invoices</h1>
                <p class="text-note" aria-live="polite">
                    <span class="md:hidden">{{ summary.short }}</span>
                    <span class="max-md:hidden">{{ summary.long }}</span>
                </p>
            </div>

            <StatusFilter v-model="selected" :statuses="allStatuses" @update:model-value="applyFilter" />

            <Link
                href="/invoices/create"
                :data="{ status: statuses }"
                view-transition
                class="group inline-flex h-11 items-center gap-2 rounded-full bg-primary pr-4 pl-1.5 text-heading-sm text-white transition-colors hover:bg-primary-soft md:h-12 md:gap-4 md:pl-2"
            >
                <span
                    class="grid size-8 place-items-center rounded-full bg-white text-primary transition-colors group-hover:text-primary-soft"
                >
                    <AppIcon name="plus" />
                </span>
                <span>New<span class="max-md:sr-only"> Invoice</span></span>
            </Link>
        </header>

        <div v-if="invoices.length > 0" class="flex flex-col items-center gap-6">
            <ul class="flex w-full flex-col gap-4">
                <li v-for="invoice in invoices" :key="invoice.number">
                    <Link
                        :href="`/invoices/${invoice.number}`"
                        class="grid grid-cols-[1fr_auto] items-center rounded-lg border border-transparent bg-surface px-6 py-5.5 md:pr-5 shadow-card transition-colors hover:border-primary md:grid-cols-[5.4rem_9rem_1fr_auto_auto_auto] md:py-[0.9375rem] lg:grid-cols-[6.4rem_9.4rem_1fr_auto_auto_auto] lg:pl-8"
                    >
                        <span class="text-heading-sm"><span class="text-steel">#</span>{{ invoice.number }}</span>
                        <span class="text-note max-md:col-start-1 max-md:row-start-2 max-md:pt-5">
                            {{ invoice.due_on ? `Due ${formatDate(invoice.due_on)}` : 'No due date' }}
                        </span>
                        <span class="truncate text-note max-md:pl-4 max-md:text-right dark:text-white">
                            {{ invoice.client_name }}
                        </span>
                        <span class="text-heading-sm max-md:col-start-1 max-md:row-start-3 max-md:pt-1">
                            {{ formatMoney(invoice.total) }}
                        </span>
                        <StatusBadge
                            :status="invoice.status"
                            class="max-md:col-start-2 max-md:row-span-2 max-md:row-start-2 max-md:self-end max-md:justify-self-end md:ml-10"
                        />
                        <AppIcon name="arrow-right" class="ml-5 text-primary max-md:hidden" />
                    </Link>
                </li>
            </ul>
            <button
                type="button"
                class="cursor-pointer text-note transition-colors hover:text-primary"
                @click="restoreDialog?.open()"
            >
                Restore sample invoices
            </button>
        </div>

        <section v-else class="flex grow flex-col items-center justify-center text-center">
            <img :src="emptyIllustration" alt="" width="242" height="200" />
            <h2 class="mt-10 text-heading-md md:mt-16">There is nothing here</h2>
            <p class="mt-5 max-w-50 text-note">
                <template v-if="statuses.length > 0">No invoice matches this filter.</template>
                <template v-else>
                    Create an invoice by clicking the <b>New<span class="max-md:hidden"> Invoice</span></b> button and
                    get started
                </template>
            </p>
            <AppButton
                v-if="statuses.length === 0"
                variant="primary"
                type="button"
                class="mt-8"
                :disabled="restoration.processing"
                @click="restoreSamples"
            >
                Restore Sample Invoices
            </AppButton>
        </section>

        <DemoNotice class="mt-auto" />

        <ConfirmDialog
            ref="restoreDialog"
            title="Restore Sample Invoices"
            action="Restore"
            :busy="restoration.processing"
            @confirm="restoreSamples"
        >
            This replaces all of your invoices with the seven samples. This action cannot be undone.
        </ConfirmDialog>
    </main>
</template>
