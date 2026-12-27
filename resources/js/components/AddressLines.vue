<script setup lang="ts">
import type { Address } from '@/types/invoice';

defineProps<{
    address: Address;
}>();
</script>

<template>
    <address class="text-label not-italic">
        <div>{{ address.street }}</div>
        <div>{{ address.city }}</div>
        <div>{{ address.post_code }}</div>
        <div>{{ address.country }}</div>
    </address>
</template>
