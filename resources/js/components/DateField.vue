<script setup lang="ts">
import { computed, ref, useId, useTemplateRef } from 'vue';
import AppIcon from '@/components/AppIcon.vue';
import { formatDate } from '@/lib/format';

defineProps<{
    label: string;
    error?: string;
}>();

const value = defineModel<string>({ required: true });
const id = useId();
const calendar = useTemplateRef('calendar');

// The first day of the month on display. Every date here is in UTC, like the ones from the server.
const month = ref<Date>();

const days = computed(() => {
    if (!month.value) {
        return [];
    }

    const first = month.value;
    const leading = (first.getUTCDay() + 6) % 7;
    const length = monthAfter(first, 1).getTime() - first.getTime();
    const weeks = Math.ceil((leading + length / 86_400_000) / 7);

    return Array.from({ length: weeks * 7 }, (_, index) => {
        const day = new Date(first);
        day.setUTCDate(1 - leading + index);

        return { iso: day.toISOString().slice(0, 10), number: day.getUTCDate(), outside: !isSameMonth(day, first) };
    });
});

function monthAfter(date: Date, count: number): Date {
    return new Date(Date.UTC(date.getUTCFullYear(), date.getUTCMonth() + count));
}

function isSameMonth(a: Date, b: Date): boolean {
    return a.getUTCMonth() === b.getUTCMonth();
}

function showPickedMonth() {
    month.value = monthAfter(value.value ? new Date(value.value) : new Date(), 0);
}

function turnMonth(count: number) {
    month.value = month.value && monthAfter(month.value, count);
}

function pick(day: string) {
    value.value = day;
    calendar.value?.hidePopover();
}
</script>

<template>
    <div class="flex min-w-0 flex-col gap-2">
        <div
            class="flex items-baseline justify-between gap-2 leading-4.25"
            :class="error ? 'text-danger' : 'text-label'"
        >
            <span :id="`${id}-label`">{{ label }}</span>
            <span v-if="error" :id="`${id}-error`" class="text-error">{{ error }}</span>
        </div>
        <button
            :id="id"
            type="button"
            :popovertarget="`${id}-calendar`"
            class="flex h-12 w-full cursor-pointer items-center justify-between gap-2 rounded-sm border bg-surface pr-4 pl-5 text-heading-sm text-ink transition-colors hover:border-primary focus:border-primary focus:outline-none has-[+:popover-open]:border-primary"
            :class="error ? 'border-danger' : 'border-line'"
            :aria-labelledby="`${id}-label ${id}`"
            :aria-invalid="error ? true : undefined"
            :aria-describedby="error ? `${id}-error` : undefined"
        >
            <template v-if="value">{{ formatDate(value) }}</template>
            <span v-else class="opacity-40">Pick a date</span>
            <AppIcon name="calendar" class="text-steel" />
        </button>
        <div
            :id="`${id}-calendar`"
            ref="calendar"
            popover
            role="dialog"
            :aria-labelledby="`${id}-label`"
            class="mt-2 popup w-60"
            @beforetoggle="showPickedMonth"
        >
            <div v-if="month" class="flex flex-col gap-4 px-4 py-6">
                <div class="flex items-center justify-between px-1 text-heading-sm">
                    <button
                        type="button"
                        class="cursor-pointer p-1.5 text-primary"
                        aria-label="Previous month"
                        @click="turnMonth(-1)"
                    >
                        <AppIcon name="arrow-left" />
                    </button>
                    <span aria-live="polite">{{ formatDate(month.toISOString()).slice(3) }}</span>
                    <button
                        type="button"
                        class="cursor-pointer p-1.5 text-primary"
                        aria-label="Next month"
                        @click="turnMonth(1)"
                    >
                        <AppIcon name="arrow-right" />
                    </button>
                </div>
                <div class="grid grid-cols-7 gap-y-1 text-center text-heading-sm">
                    <span
                        v-for="(weekday, index) in ['M', 'T', 'W', 'T', 'F', 'S', 'S']"
                        :key="index"
                        class="text-error text-note"
                        aria-hidden="true"
                    >
                        {{ weekday }}
                    </span>
                    <button
                        v-for="day in days"
                        :key="day.iso"
                        type="button"
                        class="h-7 cursor-pointer hover:text-primary-soft"
                        :class="{ 'text-primary': day.iso === value, 'opacity-20': day.outside }"
                        :aria-label="formatDate(day.iso)"
                        :aria-pressed="day.iso === value"
                        @click="pick(day.iso)"
                    >
                        {{ day.number }}
                    </button>
                </div>
            </div>
        </div>
    </div>
</template>
