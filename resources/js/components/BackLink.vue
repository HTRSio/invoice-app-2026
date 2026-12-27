<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import AppIcon from '@/components/AppIcon.vue';

defineProps<{
    href: string;
}>();
</script>

<template>
    <Link
        :href="href"
        class="inline-flex items-center gap-6 text-heading-sm text-ink transition-colors hover:text-steel dark:hover:text-[#888eb0]"
    >
        <AppIcon name="arrow-left" class="text-primary" />
        Go back
    </Link>
</template>
