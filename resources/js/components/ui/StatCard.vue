<script setup lang="ts">
import type { Component } from 'vue';

defineProps<{ label: string; value: string | number; icon: Component; hint?: string }>();
</script>

<template>
    <div class="rounded-xl border border-line bg-white p-4">
        <div class="flex items-start justify-between gap-3">
            <p class="text-[13px] font-medium text-slate-500">{{ label }}</p>
            <span
                class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-navy-50 text-navy-700 print:hidden"
            >
                <component :is="icon" :size="16" aria-hidden="true" />
            </span>
        </div>
        <p class="mt-1 text-2xl font-semibold text-navy-900">{{ value }}</p>
        <p v-if="hint" class="mt-1 text-xs text-slate-500">{{ hint }}</p>
    </div>
</template>
