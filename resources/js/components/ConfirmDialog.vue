<script setup lang="ts">
import { useId, useTemplateRef } from 'vue';
import AppButton from '@/components/AppButton.vue';

defineProps<{
    title: string;
    action: string;
    busy: boolean;
}>();

const emit = defineEmits<{ confirm: [] }>();

const titleId = useId();
const dialog = useTemplateRef('dialog');

defineExpose({
    open: () => dialog.value?.showModal(),
    close: () => dialog.value?.close(),
});
</script>

<template>
    <dialog
        ref="dialog"
        :aria-labelledby="titleId"
        class="m-auto w-[calc(100%-3rem)] max-w-[480px] rounded-lg bg-surface p-8 text-ink shadow-card backdrop:bg-black/50 md:p-12"
    >
        <h2 :id="titleId" class="text-heading-md">{{ title }}</h2>
        <p class="mt-2 leading-5.5 text-note md:mt-3"><slot /></p>
        <div class="mt-5.5 flex justify-end gap-2 md:mt-3.5">
            <AppButton type="button" @click="dialog?.close()">Cancel</AppButton>
            <AppButton variant="danger" type="button" :disabled="busy" @click="emit('confirm')">
                {{ action }}
            </AppButton>
        </div>
    </dialog>
</template>
