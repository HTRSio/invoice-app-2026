<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { computed } from 'vue';
import AddressFields from '@/components/AddressFields.vue';
import TextField from '@/components/TextField.vue';
import { formatMoney } from '@/lib/format';
import type { Address, InvoiceInput, InvoiceItemInput } from '@/types/invoice';

const { form } = defineProps<{
    form: InertiaForm<InvoiceInput>;
}>();

const paymentTerms = [
    { days: 1, label: 'Net 1 Day' },
    { days: 7, label: 'Net 7 Days' },
    { days: 14, label: 'Net 14 Days' },
    { days: 30, label: 'Net 30 Days' },
];

const errors = computed(() => form.errors as Partial<Record<string, string>>);
const hasFieldErrors = computed(() => Object.keys(errors.value).some((field) => field !== 'items'));

function addressErrors(field: 'sender_address' | 'client_address'): Partial<Record<keyof Address, string>> {
    return {
        street: errors.value[`${field}.street`],
        city: errors.value[`${field}.city`],
        post_code: errors.value[`${field}.post_code`],
        country: errors.value[`${field}.country`],
    };
}

function itemTotal(item: InvoiceItemInput): string {
    return formatMoney(String(Number(item.quantity) * Number(item.price)));
}

function addItem() {
    form.items.push({ name: '', quantity: 1, price: '' });
}

function removeItem(index: number) {
    form.items.splice(index, 1);
    // Item errors are keyed by position, so they would point at the wrong row now...
    form.clearErrors(...(Object.keys(errors.value).filter((field) => field.startsWith('items')) as 'items'[]));
}
</script>

<template>
    <div class="flex flex-col gap-10">
        <fieldset>
            <legend class="mb-6 font-semibold">Bill From</legend>
            <AddressFields v-model="form.sender_address" :errors="addressErrors('sender_address')" />
        </fieldset>

        <fieldset>
            <legend class="mb-6 font-semibold">Bill To</legend>
            <div class="flex flex-col gap-6">
                <TextField
                    v-model="form.client_name"
                    label="Client’s Name"
                    :error="errors.client_name"
                    placeholder="e.g. John Appleseed"
                />
                <TextField
                    v-model="form.client_email"
                    label="Client’s Email"
                    type="email"
                    :error="errors.client_email"
                    placeholder="e.g. email@example.com"
                />
                <AddressFields v-model="form.client_address" :errors="addressErrors('client_address')" />
            </div>
        </fieldset>

        <div class="grid gap-6 sm:grid-cols-2">
            <TextField v-model="form.issued_on" label="Invoice Date" type="date" :error="errors.issued_on" />
            <label class="flex flex-col gap-2 text-sm text-slate-600">
                Payment Terms
                <select
                    v-model="form.payment_terms"
                    class="w-full rounded border border-slate-300 px-4 py-3 font-semibold text-slate-900"
                >
                    <option v-for="term in paymentTerms" :key="term.days" :value="term.days">{{ term.label }}</option>
                </select>
            </label>
            <div class="sm:col-span-2">
                <TextField
                    v-model="form.description"
                    label="Project Description"
                    :error="errors.description"
                    placeholder="e.g. Graphic Design Service"
                />
            </div>
        </div>

        <fieldset>
            <legend class="mb-6 text-lg font-semibold">Item List</legend>
            <ul class="flex flex-col gap-6">
                <li
                    v-for="(item, index) in form.items"
                    :key="index"
                    class="grid grid-cols-2 items-start gap-4 sm:grid-cols-[1fr_6rem_8rem_7rem_auto]"
                >
                    <div class="max-sm:col-span-2">
                        <TextField v-model="item.name" label="Item Name" :error="errors[`items.${index}.name`]" />
                    </div>
                    <TextField
                        v-model="item.quantity"
                        label="Qty."
                        type="number"
                        min="1"
                        :error="errors[`items.${index}.quantity`]"
                    />
                    <TextField
                        v-model="item.price"
                        label="Price"
                        type="number"
                        min="0"
                        step="0.01"
                        :error="errors[`items.${index}.price`]"
                    />
                    <div class="flex flex-col gap-2 text-sm text-slate-600">
                        Total
                        <output class="py-3 font-semibold whitespace-nowrap">{{ itemTotal(item) }}</output>
                    </div>
                    <button
                        type="button"
                        class="mt-7 cursor-pointer justify-self-end py-3 text-sm font-semibold text-red-700 hover:underline"
                        :aria-label="`Remove item ${index + 1}`"
                        @click="removeItem(index)"
                    >
                        Remove
                    </button>
                </li>
            </ul>
            <button
                type="button"
                class="mt-6 w-full cursor-pointer rounded-full bg-slate-100 py-4 text-sm font-semibold hover:bg-slate-200"
                @click="addItem"
            >
                + Add New Item
            </button>
        </fieldset>

        <div v-if="form.hasErrors" role="alert" class="text-sm font-semibold text-red-700">
            <p v-if="hasFieldErrors">Please check the marked fields</p>
            <p v-if="errors.items">{{ errors.items }}</p>
        </div>
    </div>
</template>
