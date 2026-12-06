<script setup lang="ts">
import OrderNumber from '@/components/orders/OrderNumber.vue';
import { formatDateTime } from '@/lib/format';
import { activityLabels } from '@/lib/labels';
import type { OrderEvent } from '@/types';

defineProps<{ events: OrderEvent[] }>();
</script>

<template>
    <p v-if="events.length === 0" class="px-5 py-8 text-center text-sm text-slate-500">لا توجد نشاطات بعد</p>
    <ul v-else class="divide-y divide-line">
        <li v-for="event in events" :key="event.id" class="px-5 py-3">
            <p class="text-sm font-medium text-slate-800">{{ activityLabels[event.type] }}</p>
            <p class="mt-0.5 flex flex-wrap items-center gap-x-2 text-xs text-slate-500">
                <OrderNumber v-if="event.order" :number="event.order.number" />
                <span>{{ event.user?.name }}</span>
                <span>{{ formatDateTime(event.at) }}</span>
            </p>
        </li>
    </ul>
</template>
