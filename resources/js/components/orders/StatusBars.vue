<script setup lang="ts">
import { computed } from 'vue';
import { statusLabels } from '@/lib/labels';
import type { OrderStatus, Overview } from '@/types';

const props = defineProps<{ overview: Overview }>();

const colors: Record<OrderStatus, string> = {
    pending: 'bg-amber-500',
    in_progress: 'bg-blue-600',
    external_waiting: 'bg-violet-600',
    external_arrived: 'bg-sky-600',
    ready: 'bg-indigo-600',
    delivered: 'bg-emerald-600',
    cancelled: 'bg-slate-400',
};

const rows = computed(() => {
    const counts = (Object.keys(statusLabels) as OrderStatus[]).map((status) => ({
        status,
        count: props.overview[status],
    }));
    const max = Math.max(1, ...counts.map((row) => row.count));
    return counts.map((row) => ({ ...row, width: `${(row.count / max) * 100}%` }));
});
</script>

<!-- A plain list of labelled bars reads correctly for screen readers without a chart library. -->
<template>
    <ul class="space-y-3">
        <li v-for="row in rows" :key="row.status" class="grid grid-cols-[9rem_1fr_2.5rem] items-center gap-3 text-sm">
            <span class="truncate text-slate-600">{{ statusLabels[row.status] }}</span>
            <span class="h-2.5 overflow-hidden rounded-full bg-slate-100" aria-hidden="true">
                <span class="block h-full rounded-full" :class="colors[row.status]" :style="{ width: row.width }" />
            </span>
            <span class="ltr-num text-end font-semibold text-navy-900">{{ row.count }}</span>
        </li>
    </ul>
</template>
