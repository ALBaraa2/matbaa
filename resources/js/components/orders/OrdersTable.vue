<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import AccountBadge from '@/components/orders/AccountBadge.vue';
import LocationBadge from '@/components/orders/LocationBadge.vue';
import OrderNumber from '@/components/orders/OrderNumber.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import StatusBadge from '@/components/orders/StatusBadge.vue';
import DataTable, { type Column } from '@/components/ui/DataTable.vue';
import { formatShortDate } from '@/lib/format';
import { printTypeLabels } from '@/lib/labels';
import { canViewAccount } from '@/lib/orders';
import type { Order } from '@/types';

withDefaults(defineProps<{ orders: Order[]; empty?: string }>(), { empty: 'لا توجد طلبات' });

const page = usePage();

const columns = computed<Column[]>(() => [
    { key: 'order', header: 'الطلب' },
    { key: 'customer', header: 'الزبون' },
    { key: 'description', header: 'وصف الطباعة' },
    { key: 'status', header: 'حالة الطلب' },
    ...(canViewAccount(page.props.auth.user?.role) ? [{ key: 'account', header: 'حالة الحساب' }] : []),
    { key: 'created', header: 'تاريخ الإنشاء', class: 'whitespace-nowrap text-slate-500' },
]);
</script>

<template>
    <DataTable :columns="columns" :rows="orders" :row-key="(o) => o.id" :empty="empty">
        <template #cell-order="{ row }">
            <OrderNumber :number="row.number" />
            <div class="mt-1 flex flex-wrap gap-1">
                <PriorityBadge :priority="row.priority" />
                <LocationBadge :location="row.print_location" />
            </div>
        </template>
        <template #cell-customer="{ row }">
            <div class="min-w-36">
                <p class="font-medium text-slate-800">{{ row.customer?.name }}</p>
                <p class="ltr-num text-xs text-slate-500">{{ row.customer?.phone }}</p>
            </div>
        </template>
        <template #cell-description="{ row }">
            <div class="max-w-72 min-w-40">
                <p class="truncate text-slate-700" :title="row.description">{{ row.description }}</p>
                <p class="text-xs text-slate-500">{{ printTypeLabels[row.print_type] }}</p>
            </div>
        </template>
        <template #cell-status="{ row }">
            <StatusBadge :status="row.status" />
            <p v-if="row.status === 'ready' && row.received_for_delivery_at" class="mt-1 text-xs text-slate-500">
                {{
                    row.print_location === 'external' ? 'تم استلام المطبوعات من الجهة الخارجية' : 'استلمها موظف التسليم'
                }}
            </p>
        </template>
        <template #cell-account="{ row }">
            <AccountBadge v-if="row.account_status" :status="row.account_status" :settled="!!row.settled_at" />
            <span v-else class="text-slate-400">—</span>
        </template>
        <template #cell-created="{ row }">
            <span class="ltr-num">{{ formatShortDate(row.created_at) }}</span>
        </template>
    </DataTable>
</template>
