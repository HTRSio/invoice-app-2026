<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { useTemplateRef } from 'vue';
import AddressLines from '@/components/AddressLines.vue';
import AppButton from '@/components/AppButton.vue';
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
    <main class="mx-auto min-h-screen max-w-3xl px-6 py-12 text-slate-900">
        <Link href="/invoices" class="text-sm font-semibold hover:underline">Go back</Link>

        <div class="mt-8 flex flex-wrap items-center gap-4 rounded-lg border border-slate-200 p-6 text-sm">
            <span class="text-slate-600">Status</span>
            <StatusBadge :status="invoice.status" />
            <div class="flex flex-wrap gap-2 sm:ml-auto">
                <Link
                    :href="`/invoices/${invoice.number}/edit`"
                    class="rounded-full bg-slate-100 px-6 py-4 font-semibold text-slate-700 hover:bg-slate-200"
                >
                    Edit
                </Link>
                <AppButton variant="danger" type="button" @click="deleteDialog?.showModal()">Delete</AppButton>
                <AppButton
                    v-if="invoice.status === 'pending'"
                    variant="primary"
                    type="button"
                    :disabled="payment.processing"
                    @click="payment.post(`/invoices/${invoice.number}/payment`)"
                >
                    Mark as Paid
                </AppButton>
            </div>
        </div>

        <article class="mt-6 rounded-lg border border-slate-200 p-6 sm:p-10">
            <header class="flex flex-wrap justify-between gap-6">
                <div>
                    <h1 class="text-xl font-semibold"><span class="text-slate-500">#</span>{{ invoice.number }}</h1>
                    <p class="mt-1 text-sm text-slate-600">{{ invoice.description }}</p>
                </div>
                <AddressLines :address="invoice.sender_address" class="sm:text-right" />
            </header>

            <dl class="mt-10 grid grid-cols-2 gap-8 text-sm sm:grid-cols-3">
                <div class="flex flex-col gap-8">
                    <div>
                        <dt class="text-slate-600">Invoice Date</dt>
                        <dd class="mt-2 text-base font-semibold">
                            {{ invoice.issued_on ? formatDate(invoice.issued_on) : 'Not set' }}
                        </dd>
                    </div>
                    <div>
                        <dt class="text-slate-600">Payment Due</dt>
                        <dd class="mt-2 text-base font-semibold">
                            {{ invoice.due_on ? formatDate(invoice.due_on) : 'Not set' }}
                        </dd>
                    </div>
                </div>
                <div>
                    <dt class="text-slate-600">Bill To</dt>
                    <dd class="mt-2">
                        <span class="text-base font-semibold">{{ invoice.client_name || 'Not set' }}</span>
                        <AddressLines :address="invoice.client_address" class="mt-2" />
                    </dd>
                </div>
                <div class="max-sm:col-span-2">
                    <dt class="text-slate-600">Sent to</dt>
                    <dd class="mt-2 text-base font-semibold break-words">{{ invoice.client_email || 'Not set' }}</dd>
                </div>
            </dl>

            <table class="mt-10 w-full text-sm">
                <thead class="text-slate-600">
                    <tr>
                        <th class="pb-4 text-left font-normal">Item Name</th>
                        <th class="pb-4 pl-3 text-right font-normal max-sm:hidden">QTY.</th>
                        <th class="pb-4 pl-3 text-right font-normal max-sm:hidden">Price</th>
                        <th class="pb-4 pl-3 text-right font-normal">Total</th>
                    </tr>
                </thead>
                <tbody class="font-semibold">
                    <tr v-for="item in invoice.items" :key="item.id">
                        <td class="py-2">
                            {{ item.name }}
                            <span class="mt-1 block text-slate-600 sm:hidden">
                                {{ item.quantity }} x {{ formatMoney(item.price) }}
                            </span>
                        </td>
                        <td class="py-2 pl-3 text-right max-sm:hidden">{{ item.quantity }}</td>
                        <td class="py-2 pl-3 text-right whitespace-nowrap max-sm:hidden">
                            {{ formatMoney(item.price) }}
                        </td>
                        <td class="py-2 pl-3 text-right whitespace-nowrap">{{ formatMoney(item.total) }}</td>
                    </tr>
                </tbody>
            </table>

            <p class="mt-4 flex items-center justify-between gap-4 border-t border-slate-200 pt-6 text-sm">
                Amount Due
                <span class="text-xl font-semibold">{{ formatMoney(invoice.total) }}</span>
            </p>
        </article>

        <dialog
            ref="deleteDialog"
            aria-labelledby="delete-title"
            class="m-auto w-[calc(100%-3rem)] max-w-md rounded-lg p-8 backdrop:bg-black/50"
        >
            <h2 id="delete-title" class="text-2xl font-semibold">Confirm Deletion</h2>
            <p class="mt-3 text-sm leading-6 text-slate-600">
                Are you sure you want to delete invoice #{{ invoice.number }}? This action cannot be undone.
            </p>
            <div class="mt-6 flex justify-end gap-2">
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
