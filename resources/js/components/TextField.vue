<script setup lang="ts">
import { useId } from 'vue';

defineOptions({ inheritAttrs: false });

defineProps<{
    label: string;
    error?: string;
    compact?: boolean;
}>();

const value = defineModel<string | number>();
const id = useId();
</script>

<template>
    <div class="flex min-w-0 flex-col gap-2 text-body">
        <div
            class="flex flex-wrap items-baseline justify-between gap-x-2 leading-4.25"
            :class="[error ? 'text-danger' : 'text-label', { 'md:sr-only': compact }]"
        >
            <label :for="id">{{ label }}</label>
            <span v-if="error" :id="`${id}-error`" class="text-error">{{ error }}</span>
        </div>
        <input
            :id="id"
            v-model="value"
            type="text"
            v-bind="$attrs"
            class="h-12 w-full [appearance:textfield] rounded-sm border bg-surface px-5 text-heading-sm text-ink transition-colors placeholder:text-ink/40 hover:border-primary focus:border-primary focus:outline-none [&::-webkit-inner-spin-button]:appearance-none"
            :class="[error ? 'border-danger' : 'border-line', { 'md:px-3': compact }]"
            :aria-invalid="error ? true : undefined"
            :aria-describedby="error ? `${id}-error` : undefined"
        />
    </div>
</template>
