<script setup lang="ts">
export type HeaderTone = 'blue' | 'green' | 'violet';

defineProps<{ title: string; hint?: string; tone?: HeaderTone }>();

const toneStyles: Record<HeaderTone, string> = {
    blue: 'border-accent-600 bg-accent-600',
    green: 'border-emerald-700 bg-emerald-700',
    violet: 'border-violet-700 bg-violet-700',
};
</script>

<template>
    <header
        class="flex flex-wrap items-center justify-between gap-2 rounded-t-[11px] border-b px-5 py-3.5"
        :class="tone ? toneStyles[tone] : 'border-line'"
    >
        <div>
            <h2 class="text-[15px] font-semibold" :class="tone ? 'text-white' : 'text-navy-900'">{{ title }}</h2>
            <p v-if="hint" class="mt-0.5 text-xs" :class="tone ? 'text-white/85' : 'text-slate-500'">{{ hint }}</p>
        </div>
        <slot name="action" />
    </header>
</template>
