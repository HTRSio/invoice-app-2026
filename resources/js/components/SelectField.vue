<script setup lang="ts">
import { useId } from 'vue';
import AppIcon from '@/components/AppIcon.vue';

defineProps<{
    label: string;
    options: { value: number; label: string }[];
}>();

const value = defineModel<number>({ required: true });
const id = useId();
</script>

<template>
    <div class="flex min-w-0 flex-col gap-2">
        <label :for="id" class="leading-4.25 text-label">{{ label }}</label>
        <div class="relative">
            <select
                :id="id"
                v-model="value"
                class="select-menu h-12 w-full cursor-pointer rounded-sm border border-line bg-surface px-5 text-heading-sm text-ink transition-colors hover:border-primary focus:border-primary focus:outline-none"
            >
                <option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
            <AppIcon
                name="arrow-down"
                class="pointer-events-none absolute top-1/2 right-4 -translate-y-1/2 text-primary"
            />
        </div>
    </div>
</template>
