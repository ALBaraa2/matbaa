<script setup lang="ts">
import { statusLabels } from '@/lib/labels';
import type { OrderStatus } from '@/types';

defineProps<{ status: OrderStatus }>();

const styles: Record<OrderStatus, string> = {
    pending: 'bg-amber-50 text-amber-800 ring-amber-200',
    in_progress: 'bg-blue-50 text-blue-800 ring-blue-200',
    external_waiting: 'bg-violet-50 text-violet-800 ring-violet-200',
    external_arrived: 'bg-sky-50 text-sky-800 ring-sky-200',
    ready: 'bg-indigo-50 text-indigo-800 ring-indigo-200',
    delivered: 'bg-emerald-50 text-emerald-800 ring-emerald-200',
    cancelled: 'bg-slate-100 text-slate-600 ring-slate-200',
};

const dots: Record<OrderStatus, string> = {
    pending: 'bg-amber-500',
    in_progress: 'bg-blue-600',
    external_waiting: 'bg-violet-600',
    external_arrived: 'bg-sky-600',
    ready: 'bg-indigo-600',
    delivered: 'bg-emerald-600',
    cancelled: 'bg-slate-400',
};
</script>

<template>
    <span
        class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap ring-1 ring-inset"
        :class="styles[status]"
    >
        <span class="size-1.5 rounded-full" :class="dots[status]" aria-hidden="true" />
        {{ statusLabels[status] }}
    </span>
</template>
