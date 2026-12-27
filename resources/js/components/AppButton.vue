<script setup lang="ts">
import { Link } from '@inertiajs/vue3';

const { variant = 'secondary', href } = defineProps<{
    variant?: 'primary' | 'secondary' | 'dark' | 'danger';
    href?: string;
}>();

const colors = {
    primary: 'bg-primary text-white hover:bg-primary-soft',
    secondary: 'bg-subtle text-label hover:bg-mist hover:text-steel dark:hover:bg-white',
    dark: 'bg-[#373b53] text-note hover:bg-[#0c0e16] dark:hover:bg-surface',
    danger: 'bg-danger text-white hover:bg-danger-soft',
};
</script>

<template>
    <component
        :is="href ? Link : 'button'"
        :href="href"
        class="inline-flex h-12 cursor-pointer items-center justify-center rounded-full px-6 text-heading-sm whitespace-nowrap transition-colors disabled:cursor-default disabled:opacity-60"
        :class="colors[variant]"
    >
        <slot />
    </component>
</template>
