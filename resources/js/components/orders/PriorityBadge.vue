<script setup lang="ts">
import { Zap } from 'lucide-vue-next';
import { priorityLabels } from '@/lib/labels';
import type { OrderPriority } from '@/types';

defineProps<{ priority: OrderPriority }>();
</script>

<template>
    <span
        v-if="priority === 'urgent'"
        class="inline-flex items-center gap-1 rounded-md bg-red-600 px-2 py-0.5 text-xs font-medium whitespace-nowrap text-white"
    >
        <Zap :size="12" aria-hidden="true" />
        {{ priorityLabels.urgent }}
    </span>
    <span
        v-else
        class="inline-flex rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium whitespace-nowrap text-slate-600"
    >
        {{ priorityLabels.normal }}
    </span>
</template>
