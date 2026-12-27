<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { computed } from 'vue';
import AddressFields from '@/components/AddressFields.vue';
import AppButton from '@/components/AppButton.vue';
import AppIcon from '@/components/AppIcon.vue';
import DateField from '@/components/DateField.vue';
import SelectField from '@/components/SelectField.vue';
import TextField from '@/components/TextField.vue';
import { formatAmount } from '@/lib/format';
import type { Address, InvoiceInput, InvoiceItemInput } from '@/types/invoice';

const { form } = defineProps<{
    form: InertiaForm<InvoiceInput>;
}>();

const paymentTerms = [
    { value: 1, label: 'Net 1 Day' },
    { value: 7, label: 'Net 7 Days' },
    { value: 14, label: 'Net 14 Days' },
    { value: 30, label: 'Net 30 Days' },
];

const errors = computed(() => form.errors as Partial<Record<string, string>>);

// From tablets up an item's fields have no room for their messages, so they are listed below the form...
const summary = computed(() => {
    const itemLabels: Record<string, string> = { name: 'Item name', quantity: 'Quantity', price: 'Price' };

    const lines = Object.entries(errors.value).flatMap(([field, message]) => {
        const itemLabel = itemLabels[/^items\.\d+\.(\w+)$/.exec(field)?.[1] ?? ''];

        if (message === 'can’t be empty') {
            return 'All fields must be added';
        }
        if (itemLabel) {
            return `${itemLabel} ${message}`;
        }

        return field === 'items' ? (message ?? []) : [];
    });

    return [...new Set(lines)];
});

function addressErrors(field: 'sender_address' | 'client_address'): Partial<Record<keyof Address, string>> {
    return {
        street: errors.value[`${field}.street`],
        city: errors.value[`${field}.city`],
        post_code: errors.value[`${field}.post_code`],
        country: errors.value[`${field}.country`],
    };
}

function itemTotal(item: InvoiceItemInput): string {
    return formatAmount(String(Number(item.quantity) * Number(item.price)));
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
    <div class="flex flex-col gap-12">
        <fieldset>
            <legend class="mb-5.5 text-heading-sm text-primary">Bill From</legend>
            <AddressFields v-model="form.sender_address" :errors="addressErrors('sender_address')" />
        </fieldset>

        <fieldset>
            <legend class="mb-5.5 text-heading-sm text-primary">Bill To</legend>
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

        <div class="grid gap-6 md:grid-cols-2">
            <DateField v-model="form.issued_on" label="Invoice Date" :error="errors.issued_on" />
            <SelectField v-model="form.payment_terms" label="Payment Terms" :options="paymentTerms" />
            <div class="md:col-span-2">
                <TextField
                    v-model="form.description"
                    label="Project Description"
                    :error="errors.description"
                    placeholder="e.g. Graphic Design Service"
                />
            </div>
        </div>

        <fieldset class="max-md:mt-4 md:-mt-3">
            <legend class="mb-5.5 text-lg/8 font-bold tracking-tight text-[#777f98] md:mb-3.5">Item List</legend>
            <div
                v-if="form.items.length > 0"
                class="mb-3.5 grid grid-cols-[minmax(0,1fr)_3.25rem_6.25rem_5.25rem_0.8125rem] gap-4 text-label max-md:hidden"
                aria-hidden="true"
            >
                <span>Item Name</span>
                <span>Qty.</span>
                <span>Price</span>
                <span>Total</span>
            </div>
            <ul v-if="form.items.length > 0" class="mb-12 flex flex-col gap-12 md:mb-4.5 md:gap-4.5">
                <li
                    v-for="(item, index) in form.items"
                    :key="index"
                    class="grid grid-cols-[4rem_6.25rem_minmax(0,1fr)_0.8125rem] items-end gap-x-4 gap-y-6 md:grid-cols-[minmax(0,1fr)_3.25rem_6.25rem_5.25rem_0.8125rem]"
                >
                    <div class="max-md:col-span-full">
                        <TextField
                            v-model="item.name"
                            label="Item Name"
                            compact
                            :error="errors[`items.${index}.name`]"
                        />
                    </div>
                    <TextField
                        v-model="item.quantity"
                        label="Qty."
                        type="number"
                        min="1"
                        compact
                        class="md:text-center"
                        :error="errors[`items.${index}.quantity`]"
                    />
                    <TextField
                        v-model="item.price"
                        label="Price"
                        type="number"
                        min="0"
                        step="0.01"
                        compact
                        placeholder="0.00"
                        :error="errors[`items.${index}.price`]"
                    />
                    <div class="flex min-w-0 flex-col gap-2 text-label">
                        <span class="leading-4.25 md:sr-only">Total</span>
                        <output class="flex h-12 items-center text-heading-sm text-note">{{ itemTotal(item) }}</output>
                    </div>
                    <button
                        type="button"
                        class="grid h-12 cursor-pointer place-items-center text-[#888eb0] transition-colors hover:text-danger"
                        :aria-label="`Remove item ${index + 1}`"
                        @click="removeItem(index)"
                    >
                        <AppIcon name="delete" />
                    </button>
                </li>
            </ul>
            <AppButton type="button" class="w-full" @click="addItem"> + Add New Item </AppButton>
        </fieldset>

        <ul v-if="summary.length > 0" role="alert" class="-mt-4 text-error text-danger">
            <li v-for="line in summary" :key="line">- {{ line }}</li>
        </ul>
    </div>
</template>
