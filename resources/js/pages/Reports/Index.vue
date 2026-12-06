<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { BookUser, CircleCheck, ClipboardList, FileSpreadsheet, FileText, PackageCheck } from 'lucide-vue-next';
import { computed, reactive, watch } from 'vue';
import AccountBadge from '@/components/orders/AccountBadge.vue';
import LocationBadge from '@/components/orders/LocationBadge.vue';
import OrderNumber from '@/components/orders/OrderNumber.vue';
import PerformancePanel from '@/components/orders/PerformancePanel.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import StatusBadge from '@/components/orders/StatusBadge.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import DataTable, { type Column } from '@/components/ui/DataTable.vue';
import FormField from '@/components/ui/FormField.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import PaginationLinks from '@/components/ui/PaginationLinks.vue';
import StatCard from '@/components/ui/StatCard.vue';
import { formatDate, formatShortDate } from '@/lib/format';
import { paymentMethodLabels, printLocationLabels } from '@/lib/labels';
import { formatDuration } from '@/lib/tracking';
import { buttonClass, controlClass } from '@/lib/ui';
import type { Order, Paginated, Performance, PrintLocation } from '@/types';

interface Row extends Order {
    printing_ms: number | null;
    total_ms: number | null;
    slow: boolean;
}

const props = defineProps<{
    filters: { from: string; to: string; print_location: PrintLocation | '' };
    totals: { total: number; delivered: number; paid: number; on_account: number };
    performance: Performance;
    orders: Paginated<Row>;
}>();

const filters = reactive({ ...props.filters });

watch(
    () => [filters.from, filters.to, filters.print_location],
    () => {
        const query = Object.fromEntries(Object.entries(filters).filter(([, value]) => value));
        router.get('/reports', query, { preserveState: true, preserveScroll: true, replace: true });
    },
);

const exportUrl = computed(
    () => `/reports/export?${new URLSearchParams(Object.entries(props.filters).filter(([, v]) => v))}`,
);

const columns: Column[] = [
    { key: 'order', header: 'الطلب' },
    { key: 'customer', header: 'الزبون' },
    { key: 'status', header: 'المرحلة' },
    { key: 'account', header: 'الحساب' },
    { key: 'creator', header: 'الاستقبال', class: 'whitespace-nowrap' },
    { key: 'operator', header: 'الطباعة', class: 'whitespace-nowrap' },
    { key: 'clerk', header: 'التسليم', class: 'whitespace-nowrap' },
    { key: 'printing', header: 'مدة التنفيذ', class: 'whitespace-nowrap' },
    { key: 'total', header: 'الإجمالي', class: 'whitespace-nowrap' },
];

const dateClass = `${controlClass} h-10`;

function printReport() {
    window.print();
}
</script>

<template>
    <PageHeader title="التقارير" description="مراحل الطلبات والموظفون المسؤولون وأوقات التنفيذ خلال فترة محددة">
        <template #actions>
            <a :href="exportUrl" :class="buttonClass('secondary')"
                ><FileSpreadsheet :size="16" aria-hidden="true" /> تصدير Excel</a
            >
            <AppButton variant="secondary" @click="printReport"
                ><FileText :size="16" aria-hidden="true" /> تصدير PDF</AppButton
            >
        </template>
    </PageHeader>

    <p class="mb-4 hidden text-sm text-slate-600 print:block">
        الفترة من {{ formatDate(filters.from) }} إلى {{ formatDate(filters.to) }}
        <template v-if="filters.print_location"> · {{ printLocationLabels[filters.print_location] }}</template>
    </p>

    <AppCard class="mb-5 print:hidden">
        <div class="flex flex-wrap items-end gap-4 p-4">
            <FormField label="من تاريخ" for="from" class="w-44">
                <input id="from" v-model="filters.from" type="date" :max="filters.to" :class="dateClass" />
            </FormField>
            <FormField label="إلى تاريخ" for="to" class="w-44">
                <input id="to" v-model="filters.to" type="date" :min="filters.from" :class="dateClass" />
            </FormField>
            <FormField label="مكان الطباعة" for="location" class="w-44">
                <select id="location" v-model="filters.print_location" :class="dateClass">
                    <option value="">الكل</option>
                    <option v-for="(label, value) in printLocationLabels" :key="value" :value="value">
                        {{ label }}
                    </option>
                </select>
            </FormField>
        </div>
    </AppCard>

    <div class="mb-5 grid grid-cols-2 gap-4 xl:grid-cols-4">
        <StatCard label="إجمالي الطلبات" :value="totals.total" :icon="ClipboardList" />
        <StatCard label="الطلبات المسلّمة" :value="totals.delivered" :icon="PackageCheck" />
        <StatCard label="سُلّمت وتم الدفع" :value="totals.paid" :icon="CircleCheck" />
        <StatCard label="مرحّلة على الحساب" :value="totals.on_account" :icon="BookUser" />
    </div>

    <div class="mb-5"><PerformancePanel :performance="performance" hint="ضمن الفترة المختارة" /></div>

    <AppCard>
        <CardHeader title="الطلبات ضمن الفترة" hint="مراحل كل طلب والموظف المسؤول عنها" />
        <DataTable :columns="columns" :rows="orders.data" :row-key="(o) => o.id" empty="لا توجد طلبات ضمن هذه الفترة">
            <template #cell-order="{ row }">
                <OrderNumber :number="row.number" />
                <div class="mt-1 flex flex-wrap gap-1">
                    <PriorityBadge :priority="row.priority" />
                    <LocationBadge :location="row.print_location" />
                </div>
            </template>
            <template #cell-customer="{ row }">
                <div class="min-w-28">
                    <p>{{ row.customer?.name }}</p>
                    <p class="ltr-num text-xs text-slate-500">{{ formatShortDate(row.created_at) }}</p>
                </div>
            </template>
            <template #cell-status="{ row }"><StatusBadge :status="row.status" /></template>
            <template #cell-account="{ row }">
                <AccountBadge v-if="row.account_status" :status="row.account_status" :settled="!!row.settled_at" />
                <span v-else class="text-slate-400">—</span>
                <p v-if="row.payment_method" class="mt-1 text-xs whitespace-nowrap text-slate-500">
                    {{ paymentMethodLabels[row.payment_method] }}
                </p>
            </template>
            <template #cell-creator="{ row }">{{ row.creator?.name ?? '—' }}</template>
            <template #cell-operator="{ row }">
                {{ row.print_location === 'external' ? 'جهة خارجية' : (row.operator?.name ?? '—') }}
            </template>
            <template #cell-clerk="{ row }">{{ row.deliverer?.name ?? row.receiver?.name ?? '—' }}</template>
            <template #cell-printing="{ row }">
                <span v-if="row.printing_ms === null" class="text-slate-400">—</span>
                <div v-else-if="row.slow">
                    <p class="font-medium text-amber-800">{{ formatDuration(row.printing_ms) }}</p>
                    <p class="text-xs text-amber-800">أطول من المعتاد</p>
                </div>
                <template v-else>{{ formatDuration(row.printing_ms) }}</template>
            </template>
            <template #cell-total="{ row }">
                <template v-if="row.total_ms !== null">{{ formatDuration(row.total_ms) }}</template>
                <span v-else class="text-slate-400">—</span>
            </template>
        </DataTable>
        <PaginationLinks :page="orders" />
    </AppCard>
</template>
