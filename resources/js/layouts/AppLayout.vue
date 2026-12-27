<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import avatar from '@/assets/image-avatar.jpg';
import logo from '@/assets/logo.svg';
import AppIcon from '@/components/AppIcon.vue';
import { toggleTheme } from '@/lib/theme';
</script>

<template>
    <header
        class="sidebar sticky top-0 z-20 flex h-18 bg-sidebar md:h-20 lg:fixed lg:inset-y-0 lg:left-0 lg:h-auto lg:w-[103px] lg:flex-col lg:rounded-r-panel"
    >
        <Link
            href="/invoices"
            class="relative grid aspect-square place-items-center overflow-hidden rounded-r-panel bg-primary before:absolute before:inset-x-0 before:top-1/2 before:bottom-0 before:rounded-tl-panel before:bg-primary-soft focus-visible:-outline-offset-4 focus-visible:outline-white"
        >
            <img :src="logo" alt="Invoices" width="28" height="26" class="relative md:w-[31px] lg:w-10" />
        </Link>
        <button
            type="button"
            class="ml-auto cursor-pointer px-6 text-steel transition-colors hover:text-mist focus-visible:-outline-offset-4 md:px-8 lg:mt-auto lg:ml-0 lg:grid lg:place-items-center lg:py-8"
            aria-label="Switch between light and dark mode"
            @click="toggleTheme"
        >
            <AppIcon name="moon" class="dark:hidden" />
            <AppIcon name="sun" class="hidden dark:block" />
        </button>
        <div class="grid place-items-center border-[#494e6e] px-6 max-lg:border-l md:px-8 lg:border-t lg:px-0 lg:py-6">
            <img :src="avatar" alt="" class="size-8 rounded-full lg:size-10" />
        </div>
    </header>

    <slot />
</template>
