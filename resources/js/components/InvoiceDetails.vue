<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { useTemplateRef } from 'vue';
import AddressLines from '@/components/AddressLines.vue';
import AppButton from '@/components/AppButton.vue';
import BackLink from '@/components/BackLink.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatMoney } from '@/lib/format';
import type { Invoice } from '@/types/invoice';

const { invoice } = defineProps<{
    invoice: Invoice;
}>();

const deleteDialog = useTemplateRef('deleteDialog');
const deletion = useForm({});
const payment = useForm({});
</script>

<template>
    <main
        class="mx-auto flex max-w-[810px] flex-col px-6 pt-8 pb-36 md:px-10 md:pt-12 md:pb-12 lg:max-w-[730px] lg:px-0 lg:pt-16 lg:pb-14"
    >
        <BackLink href="/invoices" class="self-start" />

        <div class="mt-7.5 flex items-center gap-5 rounded-lg bg-surface p-6 shadow-card md:px-8 md:py-5">
            <span class="text-note max-md:mr-auto">Status</span>
            <StatusBadge :status="invoice.status" />
            <div
                class="flex gap-2 max-md:fixed max-md:inset-x-0 max-md:bottom-0 max-md:justify-end max-md:bg-surface max-md:px-6 max-md:py-5 max-md:shadow-popup md:ml-auto"
            >
                <AppButton :href="`/invoices/${invoice.number}/edit`" view-transition>Edit</AppButton>
                <AppButton variant="danger" type="button" @click="deleteDialog?.showModal()">Delete</AppButton>
                <AppButton
                    v-if="invoice.status === 'pending'"
                    variant="primary"
                    type="button"
                    class="max-md:grow"
                    :disabled="payment.processing"
                    @click="payment.post(`/invoices/${invoice.number}/payment`)"
                >
                    Mark as Paid
                </AppButton>
            </div>
        </div>

        <article class="mt-4 rounded-lg bg-surface p-6 shadow-card md:mt-6 md:p-8 lg:p-12">
            <header class="flex flex-wrap justify-between gap-x-6 gap-y-7">
                <div class="max-md:w-full">
                    <h1 class="text-heading-sm"><span class="text-steel">#</span>{{ invoice.number }}</h1>
                    <p class="mt-1 text-label md:mt-1.5">{{ invoice.description }}</p>
                </div>
                <AddressLines :address="invoice.sender_address" class="md:text-right" />
            </header>

            <dl class="mt-8 grid grid-cols-2 gap-y-8 md:mt-5 md:grid-cols-[12.25rem_12.7rem_1fr]">
                <div class="flex flex-col gap-8">
                    <div>
                        <dt class="text-label">Invoice Date</dt>
                        <dd class="mt-2.5 text-heading-sm">
                            {{ invoice.issued_on ? formatDate(invoice.issued_on) : 'Not set' }}
                        </dd>
                    </div>
                    <div>
                        <dt class="text-label">Payment Due</dt>
                        <dd class="mt-2.5 text-heading-sm">
                            {{ invoice.due_on ? formatDate(invoice.due_on) : 'Not set' }}
                        </dd>
                    </div>
                </div>
                <div class="min-w-0">
                    <dt class="text-label">Bill To</dt>
                    <dd class="mt-2.5">
                        <p class="text-heading-sm break-words">{{ invoice.client_name || 'Not set' }}</p>
                        <AddressLines :address="invoice.client_address" class="mt-1.5" />
                    </dd>
                </div>
                <div class="min-w-0 max-md:col-span-2">
                    <dt class="text-label">Sent to</dt>
                    <dd class="mt-2.5 text-heading-sm break-words">{{ invoice.client_email || 'Not set' }}</dd>
                </div>
            </dl>

            <div class="mt-10 overflow-hidden rounded-lg md:mt-11">
                <div class="bg-subtle p-6 md:px-8 md:py-7.5">
                    <table class="w-full text-heading-sm">
                        <thead class="text-body text-label max-md:sr-only">
                            <tr>
                                <th class="pb-4 text-left font-medium">Item Name</th>
                                <th class="w-16 pb-4 text-center font-medium">QTY.</th>
                                <th class="w-28 pb-4 text-right font-medium">Price</th>
                                <th class="w-34 pb-4 text-right font-medium">Total</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr
                                v-for="item in invoice.items"
                                :key="item.id"
                                class="*:py-3 max-md:first:*:pt-0 max-md:last:*:pb-0 md:*:py-3.5"
                            >
                                <td>
                                    {{ item.name }}
                                    <span class="mt-0.5 block text-steel md:hidden dark:text-[#888eb0]">
                                        {{ item.quantity }} x {{ formatMoney(item.price) }}
                                    </span>
                                </td>
                                <td class="text-center text-label max-md:hidden">{{ item.quantity }}</td>
                                <td class="text-right whitespace-nowrap text-label max-md:hidden">
                                    {{ formatMoney(item.price) }}
                                </td>
                                <td class="pl-3 text-right whitespace-nowrap">{{ formatMoney(item.total) }}</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
                <p class="flex h-20 items-center justify-between gap-4 bg-total px-6 text-white md:px-8">
                    <span class="md:hidden">Grand Total</span>
                    <span class="max-md:hidden">Amount Due</span>
                    <span class="text-heading-md">{{ formatMoney(invoice.total) }}</span>
                </p>
            </div>
        </article>

        <dialog
            ref="deleteDialog"
            aria-labelledby="delete-title"
            class="m-auto w-[calc(100%-3rem)] max-w-[480px] rounded-lg bg-surface p-8 text-ink shadow-card backdrop:bg-black/50 md:p-12"
        >
            <h2 id="delete-title" class="text-heading-md">Confirm Deletion</h2>
            <p class="mt-2 leading-5.5 text-note md:mt-3">
                Are you sure you want to delete invoice #{{ invoice.number }}? This action cannot be undone.
            </p>
            <div class="mt-5.5 flex justify-end gap-2 md:mt-3.5">
                <AppButton type="button" @click="deleteDialog?.close()">Cancel</AppButton>
                <AppButton
                    variant="danger"
                    type="button"
                    :disabled="deletion.processing"
                    @click="deletion.delete(`/invoices/${invoice.number}`)"
                >
                    Delete
                </AppButton>
            </div>
        </dialog>
    </main>
</template>
