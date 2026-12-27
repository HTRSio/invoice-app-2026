<script setup lang="ts">
const { variant = 'secondary' } = defineProps<{
    variant?: 'primary' | 'secondary' | 'danger';
}>();

const colors = {
    primary: 'bg-violet-600 text-white hover:bg-violet-700',
    secondary: 'bg-slate-100 text-slate-700 hover:bg-slate-200',
    danger: 'bg-red-700 text-white hover:bg-red-800',
};
</script>

<template>
    <button
        class="cursor-pointer rounded-full px-6 py-4 text-sm font-semibold disabled:cursor-default disabled:opacity-60"
        :class="colors[variant]"
    >
        <slot />
    </button>
</template>
