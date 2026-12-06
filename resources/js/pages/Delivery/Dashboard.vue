<script setup lang="ts">
import { computed } from 'vue';
import { BookUser, Eye, ExternalLink, HandHelping, Lock, PackageCheck, Truck } from 'lucide-vue-next';
import AccountBadge from '@/components/orders/AccountBadge.vue';
import LocationBadge from '@/components/orders/LocationBadge.vue';
import OrderActions from '@/components/orders/OrderActions.vue';
import OrderNumber from '@/components/orders/OrderNumber.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import StatusBadge from '@/components/orders/StatusBadge.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import DataTable, { type Column } from '@/components/ui/DataTable.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import StatCard from '@/components/ui/StatCard.vue';
import { formatDateTime, formatShortDate } from '@/lib/format';
import { paymentMethodLabels } from '@/lib/labels';
import type { Order } from '@/types';

const props = defineProps<{
    awaitingPickup: Order[];
    external: Order[];
    mine: Order[];
    others: Order[];
    completed: Order[];
    awaitingSettlement: Order[];
    settlementListSize: number;
    stats: { delivered_today: number; on_account: number };
}>();

const job: Column[] = [
    { key: 'order', header: 'الطلب' },
    { key: 'customer', header: 'الزبون' },
    { key: 'description', header: 'وصف الطباعة' },
];
const pickupColumns: Column[] = [
    ...job,
    { key: 'operator', header: 'موظف التنفيذ', class: 'whitespace-nowrap' },
    { key: 'completed', header: 'انتهى التنفيذ', class: 'whitespace-nowrap text-slate-500' },
    { key: 'actions', header: 'الإجراءات' },
];
const externalColumns: Column[] = [
    ...job,
    { key: 'status', header: 'الحالة' },
    { key: 'dates', header: 'التاريخ', class: 'text-xs text-slate-500' },
    { key: 'actions', header: 'الإجراءات' },
];
const heldColumns: Column[] = [
    ...job,
    { key: 'received', header: 'وقت الاستلام', class: 'whitespace-nowrap text-slate-500' },
    { key: 'actions', header: 'الإجراءات' },
];
const othersColumns: Column[] = [
    ...job,
    { key: 'received', header: 'وقت الاستلام', class: 'whitespace-nowrap text-slate-500' },
    { key: 'holder', header: 'الموظف المسؤول' },
];
const settlementColumns: Column[] = [
    { key: 'order', header: 'الطلب' },
    { key: 'customer', header: 'الزبون' },
    { key: 'delivered', header: 'تاريخ التسليم', class: 'whitespace-nowrap text-slate-500' },
    { key: 'clerk', header: 'موظف التسليم', class: 'whitespace-nowrap' },
    { key: 'actions', header: 'الإجراءات' },
];
const completedColumns: Column[] = [
    { key: 'order', header: 'الطلب' },
    { key: 'customer', header: 'الزبون' },
    { key: 'account', header: 'حالة الحساب' },
    { key: 'method', header: 'طريقة الدفع', class: 'whitespace-nowrap' },
    { key: 'clerk', header: 'موظف التسليم', class: 'whitespace-nowrap' },
    { key: 'delivered', header: 'تاريخ ووقت التسليم', class: 'whitespace-nowrap text-slate-500' },
];

const sections = computed(() => [
    {
        key: 'pickup',
        title: `طلبات جاهزة بانتظار الاستلام (${props.awaitingPickup.length})`,
        tone: 'blue' as const,
        rows: props.awaitingPickup,
        columns: pickupColumns,
        empty: 'لا توجد طلبات جاهزة بانتظار الاستلام',
    },
    {
        key: 'external',
        title: `طلبات الطباعة الخارجية (${props.external.length})`,
        hint: 'تابع وصول المطبوعات من الجهة الخارجية',
        tone: 'violet' as const,
        rows: props.external,
        columns: externalColumns,
        empty: 'لا توجد طلبات طباعة خارجية بانتظار الوصول',
    },
    {
        key: 'mine',
        title: `طلبات استلمتها وجاهزة للتسليم (${props.mine.length})`,
        tone: 'green' as const,
        rows: props.mine,
        columns: heldColumns,
        empty: 'لا توجد مطبوعات بحوزتك حالياً',
    },
]);
</script>

<template>
    <PageHeader
        title="لوحة التسليم والتحصيل"
        description="استلم المطبوعات الجاهزة وتابع وصول الطباعة الخارجية، ثم أكّد التسليم عند وصولها إلى الزبون"
    />

    <div class="mb-6 grid grid-cols-2 gap-4 xl:grid-cols-5">
        <StatCard label="جاهزة بانتظار الاستلام" :value="awaitingPickup.length" :icon="Truck" />
        <StatCard label="طباعة خارجية قيد المتابعة" :value="external.length" :icon="ExternalLink" />
        <StatCard label="استلمتها للتسليم" :value="mine.length" :icon="HandHelping" />
        <StatCard label="سُلّمت اليوم" :value="stats.delivered_today" :icon="PackageCheck" />
        <StatCard label="مرحّلة على الحساب" :value="stats.on_account" :icon="BookUser" />
    </div>

    <div class="space-y-5">
        <template v-for="section in sections" :key="section.key">
            <AppCard>
                <CardHeader :title="section.title" :tone="section.tone" :hint="section.hint" />
                <DataTable
                    :columns="section.columns"
                    :rows="section.rows"
                    :row-key="(o) => o.id"
                    :empty="section.empty"
                >
                    <template #cell-order="{ row }">
                        <OrderNumber :number="row.number" />
                        <div class="mt-1 flex flex-wrap gap-1">
                            <PriorityBadge :priority="row.priority" />
                            <LocationBadge :location="row.print_location" />
                        </div>
                    </template>
                    <template #cell-customer="{ row }">
                        <p class="font-medium text-slate-800">{{ row.customer?.name }}</p>
                        <p class="ltr-num text-xs text-slate-500">{{ row.customer?.phone }}</p>
                    </template>
                    <template #cell-description="{ row }"><p class="min-w-32">{{ row.description }}</p></template>
                    <template #cell-operator="{ row }">{{ row.operator?.name }}</template>
                    <template #cell-completed="{ row }">{{
                        row.completed_at ? formatDateTime(row.completed_at) : ''
                    }}</template>
                    <template #cell-received="{ row }">{{
                        row.received_for_delivery_at ? formatDateTime(row.received_for_delivery_at) : ''
                    }}</template>
                    <template #cell-status="{ row }"><StatusBadge :status="row.status" /></template>
                    <template #cell-dates="{ row }">
                        <div class="leading-5 whitespace-nowrap">
                            <p>سُجّل: <span class="ltr-num">{{ formatShortDate(row.created_at) }}</span></p>
                            <p v-if="row.external_arrived_at">
                                وصل: <span class="ltr-num">{{ formatShortDate(row.external_arrived_at) }}</span>
                            </p>
                        </div>
                    </template>
                    <template #cell-actions="{ row }">
                        <div class="flex items-center gap-2">
                            <OrderActions :order="row" :can-cancel="false" />
                            <AppButton
                                :href="`/orders/${row.number}`"
                                variant="ghost"
                                size="sm"
                                :aria-label="`تفاصيل الطلب ${row.number}`"
                            >
                                <Eye :size="15" aria-hidden="true" />
                            </AppButton>
                        </div>
                    </template>
                </DataTable>
            </AppCard>
        </template>

        <AppCard v-if="others.length > 0">
            <CardHeader :title="`لدى موظفي تسليم آخرين (${others.length})`" />
            <DataTable :columns="othersColumns" :rows="others" :row-key="(o) => o.id">
                <template #cell-order="{ row }"><OrderNumber :number="row.number" /></template>
                <template #cell-customer="{ row }">{{ row.customer?.name }}</template>
                <template #cell-received="{ row }">{{
                    row.received_for_delivery_at ? formatDateTime(row.received_for_delivery_at) : ''
                }}</template>
                <template #cell-holder="{ row }">
                    <span class="inline-flex items-center gap-1.5 text-[13px] whitespace-nowrap text-slate-500">
                        <Lock :size="13" aria-hidden="true" /> لدى {{ row.receiver?.name }}
                    </span>
                </template>
            </DataTable>
        </AppCard>

        <AppCard>
            <CardHeader
                :title="`حسابات مرحّلة بانتظار التسوية (${stats.on_account})`"
                :hint="
                    stats.on_account > awaitingSettlement.length
                        ? `أقدم ${awaitingSettlement.length} حساباً. سجّل السداد عندما يدفع الزبون المبلغ المرحّل`
                        : 'سجّل السداد عندما يدفع الزبون المبلغ المرحّل'
                "
            >
                <template v-if="stats.on_account > awaitingSettlement.length" #action>
                    <AppButton href="/orders?account_status=unsettled" variant="ghost" size="sm">عرض الكل</AppButton>
                </template>
            </CardHeader>
            <DataTable
                :columns="settlementColumns"
                :rows="awaitingSettlement"
                :row-key="(o) => o.id"
                empty="لا توجد حسابات مرحّلة بانتظار التسوية"
            >
                <template #cell-order="{ row }"><OrderNumber :number="row.number" /></template>
                <template #cell-customer="{ row }">
                    <p class="font-medium text-slate-800">{{ row.customer?.name }}</p>
                    <p class="ltr-num text-xs text-slate-500">{{ row.customer?.phone }}</p>
                </template>
                <template #cell-delivered="{ row }">{{
                    row.delivered_at ? formatDateTime(row.delivered_at) : ''
                }}</template>
                <template #cell-clerk="{ row }">{{ row.deliverer?.name }}</template>
                <template #cell-actions="{ row }">
                    <div class="flex items-center gap-2">
                        <OrderActions :order="row" :can-cancel="false" can-settle />
                        <AppButton
                            :href="`/orders/${row.number}`"
                            variant="ghost"
                            size="sm"
                            :aria-label="`تفاصيل الطلب ${row.number}`"
                        >
                            <Eye :size="15" aria-hidden="true" />
                        </AppButton>
                    </div>
                </template>
            </DataTable>
        </AppCard>

        <AppCard>
            <CardHeader title="آخر الطلبات المسلّمة" hint="آخر 20 طلباً" />
            <DataTable
                :columns="completedColumns"
                :rows="completed"
                :row-key="(o) => o.id"
                empty="لا توجد طلبات مسلّمة بعد"
            >
                <template #cell-order="{ row }"><OrderNumber :number="row.number" /></template>
                <template #cell-customer="{ row }">{{ row.customer?.name }}</template>
                <template #cell-account="{ row }">
                    <AccountBadge v-if="row.account_status" :status="row.account_status" :settled="!!row.settled_at" />
                </template>
                <template #cell-method="{ row }">
                    <template v-if="row.payment_method">{{ paymentMethodLabels[row.payment_method] }}</template>
                    <span v-else class="text-slate-400">—</span>
                </template>
                <template #cell-clerk="{ row }">{{ row.deliverer?.name }}</template>
                <template #cell-delivered="{ row }">{{
                    row.delivered_at ? formatDateTime(row.delivered_at) : ''
                }}</template>
            </DataTable>
        </AppCard>
    </div>
</template>
