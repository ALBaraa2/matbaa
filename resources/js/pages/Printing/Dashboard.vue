<script setup lang="ts">
import { CheckCheck, Clock, Lock, Printer } from 'lucide-vue-next';
import { computed, ref } from 'vue';
import JobCard from '@/components/orders/JobCard.vue';
import OrderNumber from '@/components/orders/OrderNumber.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import StatCard from '@/components/ui/StatCard.vue';
import { formatTime } from '@/lib/format';
import { priorityLabels } from '@/lib/labels';
import type { Order, OrderPriority } from '@/types';

const props = defineProps<{ waiting: Order[]; mine: Order[]; others: Order[]; doneToday: Order[] }>();

const priority = ref<OrderPriority | 'all'>('all');
const filters: { value: OrderPriority | 'all'; label: string }[] = [
    { value: 'all', label: 'الكل' },
    { value: 'urgent', label: priorityLabels.urgent },
    { value: 'normal', label: priorityLabels.normal },
];

const matches = (order: Order) => priority.value === 'all' || order.priority === priority.value;
const waiting = computed(() => props.waiting.filter(matches));
const mine = computed(() => props.mine.filter(matches));
const others = computed(() => props.others.filter(matches));
const emptyText = (all: string) => (priority.value === 'all' ? all : 'لا توجد طلبات بهذه الأولوية');
</script>

<template>
    <PageHeader
        title="لوحة التنفيذ"
        description="يختفي الطلب من قائمة الانتظار بمجرد أن يستلمه موظف، حتى لا يستلمه موظفان معاً"
    />

    <div class="mb-6 grid grid-cols-2 gap-4 lg:grid-cols-3">
        <StatCard label="بانتظار التنفيذ" :value="props.waiting.length" :icon="Clock" />
        <StatCard label="قيد التنفيذ معي" :value="props.mine.length" :icon="Printer" />
        <StatCard label="اكتمل تنفيذها اليوم" :value="doneToday.length" :icon="CheckCheck" />
    </div>

    <div class="mb-4 flex flex-wrap items-center gap-2" role="group" aria-label="تصفية حسب الأولوية">
        <span class="text-[13px] font-medium text-slate-600">الأولوية:</span>
        <button
            v-for="filter in filters"
            :key="filter.value"
            type="button"
            :aria-pressed="priority === filter.value"
            class="h-8 rounded-lg border px-3 text-[13px] font-medium transition-colors"
            :class="
                priority === filter.value
                    ? 'border-navy-900 bg-navy-900 text-white'
                    : 'border-line bg-white text-slate-600 hover:bg-slate-50'
            "
            @click="priority = filter.value"
        >
            {{ filter.label }}
        </button>
    </div>

    <div class="grid items-start gap-5 lg:grid-cols-2">
        <AppCard>
            <CardHeader :title="`بانتظار التنفيذ (${waiting.length})`" tone="blue" />
            <div class="space-y-3 p-4">
                <p v-if="waiting.length === 0" class="py-8 text-center text-sm text-slate-500">
                    {{ emptyText('لا توجد طلبات بانتظار التنفيذ') }}
                </p>
                <JobCard v-for="order in waiting" :key="order.id" :order="order" />
            </div>
        </AppCard>
        <AppCard>
            <CardHeader :title="`طلباتي قيد التنفيذ (${mine.length})`" tone="green" />
            <div class="space-y-3 p-4">
                <p v-if="mine.length === 0" class="py-8 text-center text-sm text-slate-500">
                    {{ emptyText('لم تستلم أي طلب بعد') }}
                </p>
                <JobCard v-for="order in mine" :key="order.id" :order="order" />
            </div>
        </AppCard>
    </div>

    <AppCard v-if="others.length > 0" class="mt-5">
        <CardHeader :title="`قيد التنفيذ لدى موظفين آخرين (${others.length})`" />
        <ul class="divide-y divide-line">
            <li
                v-for="order in others"
                :key="order.id"
                class="flex flex-wrap items-center gap-x-4 gap-y-1 px-5 py-3 text-sm"
            >
                <OrderNumber :number="order.number" />
                <PriorityBadge :priority="order.priority" />
                <span class="min-w-0 flex-1 text-slate-700">{{ order.description }}</span>
                <span class="inline-flex items-center gap-1.5 text-[13px] text-slate-500">
                    <Lock :size="13" aria-hidden="true" /> يعمل عليه {{ order.operator?.name }}
                </span>
            </li>
        </ul>
    </AppCard>

    <AppCard v-if="doneToday.length > 0" class="mt-5">
        <CardHeader title="اكتمل اليوم" />
        <ul class="divide-y divide-line">
            <li
                v-for="order in doneToday"
                :key="order.id"
                class="flex flex-wrap items-center gap-x-4 gap-y-1 px-5 py-3 text-sm"
            >
                <OrderNumber :number="order.number" />
                <PriorityBadge :priority="order.priority" />
                <span class="min-w-0 flex-1 text-slate-700">{{ order.description }}</span>
                <span v-if="order.completed_at" class="text-xs text-slate-500">{{
                    formatTime(order.completed_at)
                }}</span>
            </li>
        </ul>
    </AppCard>
</template>
