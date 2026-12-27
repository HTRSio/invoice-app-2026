<script setup lang="ts">
import BackLink from '@/components/BackLink.vue';

defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <main
        class="flex min-h-[calc(100dvh-5rem)] flex-col items-center justify-center gap-6 px-6 text-center lg:min-h-dvh"
    >
        <h1 class="text-heading-lg">{{ error.status }}</h1>
        <p class="text-note">{{ error.message }}</p>
        <BackLink href="/invoices" />
    </main>
</template>
