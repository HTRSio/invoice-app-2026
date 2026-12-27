<script setup lang="ts">
import TextField from '@/components/TextField.vue';
import type { Address } from '@/types/invoice';

defineProps<{
    errors: Partial<Record<keyof Address, string>>;
}>();

const address = defineModel<Address>({ required: true });
</script>

<template>
    <div class="grid grid-cols-2 gap-6 md:grid-cols-3">
        <div class="col-span-full">
            <TextField
                v-model="address.street"
                label="Street Address"
                :error="errors.street"
                placeholder="e.g. 123 Example Street"
            />
        </div>
        <TextField v-model="address.city" label="City" :error="errors.city" placeholder="e.g. London" />
        <TextField v-model="address.post_code" label="Post Code" :error="errors.post_code" placeholder="e.g. 10000" />
        <div class="max-md:col-span-full">
            <TextField v-model="address.country" label="Country" :error="errors.country" placeholder="e.g. UK" />
        </div>
    </div>
</template>
