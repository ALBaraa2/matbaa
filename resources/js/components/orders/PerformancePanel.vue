<script setup lang="ts">
import { Timer } from 'lucide-vue-next';
import OrderNumber from '@/components/orders/OrderNumber.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import { formatDuration, SLOW_FACTOR } from '@/lib/tracking';
import type { Performance } from '@/types';

defineProps<{ performance: Performance; hint?: string }>();
</script>

<template>
    <div class="grid items-start gap-5 xl:grid-cols-3">
        <AppCard>
            <CardHeader title="وقت التنفيذ" :hint="hint" />
            <div class="flex items-center gap-3 border-b border-line px-5 py-4">
                <span class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-navy-50 text-navy-700">
                    <Timer :size="18" aria-hidden="true" />
                </span>
                <div>
                    <p class="text-[13px] text-slate-500">متوسط وقت التنفيذ</p>
                    <p class="text-lg font-semibold text-navy-900">
                        {{ performance.average_ms === null ? '—' : formatDuration(performance.average_ms) }}
                    </p>
                </div>
            </div>
            <div class="px-5 pt-3 pb-1">
                <p class="text-[13px] font-medium text-slate-700">أطول من المعتاد ({{ performance.slow.length }})</p>
                <p v-if="performance.threshold_ms !== null" class="mt-0.5 text-xs text-slate-500">
                    أكثر من {{ SLOW_FACTOR }} ضعف المتوسط، أي فوق {{ formatDuration(performance.threshold_ms) }}
                </p>
            </div>
            <p v-if="performance.slow.length === 0" class="px-5 pt-2 pb-4 text-sm text-slate-500">
                لا توجد طلبات أطول من المعتاد
            </p>
            <ul v-else class="divide-y divide-line">
                <li
                    v-for="order in performance.slow"
                    :key="order.number"
                    class="flex flex-wrap items-center justify-between gap-x-3 gap-y-0.5 px-5 py-2.5 text-sm"
                >
                    <OrderNumber :number="order.number" />
                    <span class="font-medium text-amber-800">{{ formatDuration(order.printing_ms) }}</span>
                </li>
            </ul>
        </AppCard>

        <AppCard>
            <CardHeader title="طلبات أنجزها موظفو الطباعة" :hint="hint" />
            <ul class="divide-y divide-line">
                <li
                    v-for="staff in performance.operators"
                    :key="staff.id"
                    class="flex items-center justify-between gap-3 px-5 py-3"
                >
                    <div class="min-w-0">
                        <p class="truncate text-sm font-medium text-slate-800">{{ staff.name }}</p>
                        <p v-if="staff.average_ms !== null" class="mt-0.5 text-xs text-slate-500">
                            متوسط التنفيذ: {{ formatDuration(staff.average_ms) }}
                        </p>
                    </div>
                    <span class="ltr-num text-lg font-semibold text-navy-900">{{ staff.count }}</span>
                </li>
            </ul>
        </AppCard>

        <AppCard>
            <CardHeader title="طلبات سلّمها موظفو التسليم" :hint="hint" />
            <ul class="divide-y divide-line">
                <li
                    v-for="staff in performance.clerks"
                    :key="staff.id"
                    class="flex items-center justify-between gap-3 px-5 py-3"
                >
                    <p class="truncate text-sm font-medium text-slate-800">{{ staff.name }}</p>
                    <span class="ltr-num text-lg font-semibold text-navy-900">{{ staff.count }}</span>
                </li>
            </ul>
        </AppCard>
    </div>
</template>
