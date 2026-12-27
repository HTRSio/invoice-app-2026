<script setup lang="ts">
import BackLink from '@/components/BackLink.vue';

defineProps<{
    closeHref: string;
}>();

defineEmits<{
    submit: [];
}>();
</script>

<template>
    <div inert class="h-[calc(100dvh-5rem)] overflow-hidden max-md:hidden lg:h-dvh">
        <slot name="background" />
    </div>
    <div class="fixed inset-0 z-10 bg-black/50 max-md:hidden" />

    <main
        class="drawer z-10 bg-drawer md:fixed md:top-20 md:bottom-0 md:left-0 md:w-[616px] md:overflow-hidden md:rounded-r-panel lg:top-0 lg:w-[719px] lg:pl-[103px]"
    >
        <form
            novalidate
            class="flex min-h-[calc(100dvh-4.5rem)] flex-col md:h-full md:min-h-0"
            @submit.prevent="$emit('submit')"
        >
            <div
                class="flex grow flex-col px-6 pt-8 pb-22 md:mr-8 md:min-h-0 md:shrink md:basis-0 md:drawer-scroll md:pt-14 md:pr-4 md:pb-12 md:pl-14"
            >
                <BackLink :href="closeHref" class="mb-6.5 self-start md:hidden" />
                <h1 class="text-heading-md"><slot name="title" /></h1>
                <p class="mt-1 mb-5.5 text-note md:mb-8">This is a demo. Please don’t enter real data.</p>
                <slot />
            </div>

            <footer
                class="sticky bottom-0 flex flex-wrap justify-end gap-1.5 bg-surface px-6 py-5.5 before:pointer-events-none before:absolute before:inset-x-0 before:bottom-full before:h-16 before:bg-linear-to-t before:from-black/10 md:relative md:gap-2 md:bg-drawer md:px-14 md:py-7.75 md:before:h-24"
            >
                <slot name="buttons" />
            </footer>
        </form>
    </main>
</template>
