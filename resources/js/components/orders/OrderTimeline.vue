<script setup lang="ts">
import {
    Ban,
    CircleCheck,
    FilePlus2,
    HandHelping,
    PackageCheck,
    PackageOpen,
    Play,
    PrinterCheck,
    ReceiptText,
    Wallet,
} from 'lucide-vue-next';
import { computed, type Component } from 'vue';
import { activityLabels, paymentMethodLabels, stageNames } from '@/lib/labels';
import { formatDate, formatTime } from '@/lib/format';
import { describeAccount } from '@/lib/orders';
import type { EventType, Order, OrderEvent } from '@/types';

const props = defineProps<{ order: Order; showAccount: boolean }>();

const icons: Record<EventType, Component> = {
    created: FilePlus2,
    started: Play,
    completed: PrinterCheck,
    received_for_delivery: HandHelping,
    external_arrived: PackageOpen,
    external_received: HandHelping,
    external_ready: CircleCheck,
    delivered: PackageCheck,
    account_recorded: ReceiptText,
    account_settled: Wallet,
    cancelled: Ban,
};

const stagesByLocation: Record<Order['print_location'], EventType[]> = {
    internal: ['started', 'completed', 'received_for_delivery', 'delivered', 'account_recorded'],
    external: ['external_arrived', 'external_received', 'external_ready', 'delivered', 'account_recorded'],
};

const events = computed(() => props.order.events ?? []);

function eventLabel(event: OrderEvent) {
    const account = event.details?.account_status;
    const method = event.details?.payment_method;
    if (account) return `${activityLabels[event.type]}: ${describeAccount(account, method)}`;
    if (event.type === 'account_settled' && method)
        return `${activityLabels[event.type]}: ${paymentMethodLabels[method]}`;
    return activityLabels[event.type];
}
const remaining = computed(() => {
    if (props.order.status === 'cancelled') return [];
    const done = new Set(events.value.map((e) => e.type));
    return stagesByLocation[props.order.print_location].filter(
        (type) => !done.has(type) && (props.showAccount || type !== 'account_recorded'),
    );
});
</script>

<template>
    <ol>
        <li v-for="event in events" :key="event.id" class="relative flex gap-3 pb-5 last:pb-0">
            <span
                class="absolute start-[15px] top-8 bottom-0 w-px bg-navy-200 [li:last-child_&]:hidden"
                aria-hidden="true"
            />
            <span
                class="z-10 flex size-[31px] shrink-0 items-center justify-center rounded-full"
                :class="event.type === 'cancelled' ? 'bg-red-50 text-red-700' : 'bg-navy-900 text-white'"
            >
                <component :is="icons[event.type]" :size="14" aria-hidden="true" />
            </span>
            <div class="min-w-0 pt-0.5">
                <p class="text-sm font-medium text-slate-800">{{ eventLabel(event) }}</p>
                <p class="mt-0.5 text-xs leading-5 text-slate-500">بواسطة {{ event.user?.name }}</p>
                <p class="text-xs leading-5 text-slate-500">
                    <span class="font-medium text-slate-600">{{ formatTime(event.at) }}</span> ·
                    {{ formatDate(event.at) }}
                </p>
            </div>
        </li>
        <li v-for="type in remaining" :key="type" class="relative flex gap-3 pb-5 last:pb-0">
            <span
                class="absolute start-[15px] top-8 bottom-0 w-px bg-line [li:last-child_&]:hidden"
                aria-hidden="true"
            />
            <span
                class="z-10 flex size-[31px] shrink-0 items-center justify-center rounded-full bg-slate-100 text-slate-400"
            >
                <component :is="icons[type]" :size="14" aria-hidden="true" />
            </span>
            <div class="min-w-0 pt-0.5">
                <p class="text-sm font-medium text-slate-400">{{ stageNames[type] }}</p>
                <p class="mt-0.5 text-xs text-slate-400">لم يتم بعد</p>
            </div>
        </li>
    </ol>
</template>
