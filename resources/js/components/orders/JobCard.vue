<script setup lang="ts">
import { Eye, FileText } from 'lucide-vue-next';
import OrderActions from '@/components/orders/OrderActions.vue';
import OrderNumber from '@/components/orders/OrderNumber.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import AppButton from '@/components/ui/AppButton.vue';
import { formatDateTime } from '@/lib/format';
import { printTypeLabels } from '@/lib/labels';
import type { Order } from '@/types';

defineProps<{ order: Order }>();
</script>

<template>
    <article class="rounded-lg border p-4" :class="order.priority === 'urgent' ? 'border-red-300' : 'border-line'">
        <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
                <OrderNumber :number="order.number" />
                <h3 class="mt-1 text-sm font-semibold text-slate-800">{{ order.description }}</h3>
                <p class="text-xs text-slate-500">{{ order.customer?.name }}</p>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
                <PriorityBadge :priority="order.priority" />
                <span class="rounded-md bg-navy-50 px-2 py-0.5 text-xs font-medium text-navy-800">{{
                    printTypeLabels[order.print_type]
                }}</span>
            </div>
        </div>

        <dl class="mt-3 grid grid-cols-2 gap-x-4 gap-y-1.5 rounded-lg bg-slate-50 p-3 text-[13px]">
            <div class="flex justify-between gap-2">
                <dt class="text-slate-500">الصفحات</dt>
                <dd class="ltr-num font-medium">{{ order.pages }}</dd>
            </div>
            <div class="flex justify-between gap-2">
                <dt class="text-slate-500">النسخ</dt>
                <dd class="ltr-num font-medium">{{ order.copies }}</dd>
            </div>
            <div class="col-span-2 flex justify-between gap-2">
                <dt class="text-slate-500">الورق</dt>
                <dd class="font-medium">{{ order.paper_type }}</dd>
            </div>
            <div v-if="order.specs" class="col-span-2 flex justify-between gap-4">
                <dt class="shrink-0 text-slate-500">المواصفات</dt>
                <dd class="text-end font-medium">{{ order.specs }}</dd>
            </div>
        </dl>

        <p v-if="order.notes" class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-[13px] text-amber-950">
            {{ order.notes }}
        </p>

        <div class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-500">
            <span v-if="order.status === 'in_progress' && order.started_at"
                >استلمته {{ formatDateTime(order.started_at) }}</span
            >
            <span v-else>{{ formatDateTime(order.created_at) }}</span>
            <span v-if="order.attachment" class="inline-flex items-center gap-1 text-accent-700">
                <FileText :size="13" aria-hidden="true" /> ملف مرفق
            </span>
        </div>

        <div class="mt-3 flex items-center justify-between gap-2 border-t border-line pt-3">
            <AppButton :href="`/orders/${order.number}`" variant="secondary" size="sm">
                <Eye :size="14" aria-hidden="true" /> التفاصيل
            </AppButton>
            <div class="flex gap-2"><OrderActions :order="order" :can-cancel="false" /></div>
        </div>
    </article>
</template>
