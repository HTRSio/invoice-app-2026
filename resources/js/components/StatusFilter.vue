<script setup lang="ts">
import { useId } from 'vue';
import AppIcon from '@/components/AppIcon.vue';
import type { InvoiceStatus } from '@/types/invoice';

defineProps<{
    statuses: InvoiceStatus[];
}>();

const selected = defineModel<InvoiceStatus[]>({ required: true });
const menu = useId();
</script>

<template>
    <button
        type="button"
        :popovertarget="menu"
        class="group inline-flex h-11 cursor-pointer items-center gap-3 text-heading-sm md:h-12 md:gap-4"
    >
        <span>Filter<span class="max-md:sr-only"> by status</span></span>
        <AppIcon name="arrow-down" class="text-primary transition-transform group-has-[+:popover-open]:rotate-180" />
    </button>
    <fieldset :id="menu" popover class="mt-2 popup w-48">
        <legend class="sr-only">Filter by status</legend>
        <div class="flex flex-col gap-4 p-6">
            <label
                v-for="status in statuses"
                :key="status"
                class="group flex cursor-pointer items-center gap-3 text-heading-sm leading-4 capitalize"
            >
                <span class="relative grid place-items-center">
                    <input
                        v-model="selected"
                        type="checkbox"
                        :value="status"
                        class="peer size-4 cursor-pointer appearance-none rounded-xs border border-transparent bg-mist group-hover:border-primary checked:bg-primary dark:not-checked:bg-surface"
                    />
                    <AppIcon
                        name="check"
                        class="pointer-events-none absolute text-white opacity-0 peer-checked:opacity-100"
                    />
                </span>
                {{ status }}
            </label>
        </div>
    </fieldset>
</template>
