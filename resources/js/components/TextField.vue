<script setup lang="ts">
import { useId } from 'vue';

defineOptions({ inheritAttrs: false });

defineProps<{
    label: string;
    error?: string;
}>();

const value = defineModel<string | number>();
const id = useId();
</script>

<template>
    <div class="flex min-w-0 flex-col gap-2 text-sm">
        <div class="flex flex-wrap justify-between gap-x-2" :class="error ? 'text-red-700' : 'text-slate-600'">
            <label :for="id">{{ label }}</label>
            <span v-if="error" :id="`${id}-error`">{{ error }}</span>
        </div>
        <input
            :id="id"
            v-model="value"
            type="text"
            v-bind="$attrs"
            class="w-full rounded border px-4 py-3 font-semibold"
            :class="error ? 'border-red-700' : 'border-slate-300'"
            :aria-invalid="error ? true : undefined"
            :aria-describedby="error ? `${id}-error` : undefined"
        />
    </div>
</template>
