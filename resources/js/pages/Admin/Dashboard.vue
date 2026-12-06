<script setup lang="ts">
import {
    ArrowLeft,
    BarChart3,
    BookUser,
    CalendarDays,
    CircleCheck,
    ClipboardList,
    Clock,
    PackageCheck,
    Printer,
    Truck,
} from 'lucide-vue-next';
import ActivityList from '@/components/orders/ActivityList.vue';
import OrdersTable from '@/components/orders/OrdersTable.vue';
import PerformancePanel from '@/components/orders/PerformancePanel.vue';
import StatusBars from '@/components/orders/StatusBars.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import StatCard from '@/components/ui/StatCard.vue';
import type { Order, OrderEvent, Overview, Performance } from '@/types';

defineProps<{
    overview: Overview;
    performance: Performance;
    performanceDays: number;
    activity: OrderEvent[];
    latest: Order[];
}>();
</script>

<template>
    <PageHeader title="لوحة الإدارة" description="نظرة شاملة على سير العمل وحالات الحساب">
        <template #actions>
            <AppButton href="/reports" variant="secondary"
                ><BarChart3 :size="16" aria-hidden="true" /> عرض التقارير</AppButton
            >
        </template>
    </PageHeader>

    <div class="mb-6 grid grid-cols-2 gap-4 xl:grid-cols-4">
        <StatCard label="إجمالي الطلبات" :value="overview.total" :icon="ClipboardList" />
        <StatCard label="طلبات اليوم" :value="overview.today" :icon="CalendarDays" />
        <StatCard label="بانتظار التنفيذ" :value="overview.pending" :icon="Clock" />
        <StatCard label="الطلبات قيد التنفيذ" :value="overview.in_progress" :icon="Printer" />
        <StatCard label="الطلبات الجاهزة للتسليم" :value="overview.ready" :icon="Truck" />
        <StatCard label="الطلبات المسلّمة" :value="overview.delivered" :icon="PackageCheck" />
        <StatCard label="سُلّمت وتم الدفع" :value="overview.paid" :icon="CircleCheck" />
        <StatCard label="مرحّلة على الحساب" :value="overview.on_account" :icon="BookUser" />
    </div>

    <div class="mb-5 grid items-start gap-5 xl:grid-cols-[1fr_24rem]">
        <AppCard>
            <CardHeader title="الطلبات حسب الحالة" />
            <div class="p-5"><StatusBars :overview="overview" /></div>
        </AppCard>
        <AppCard>
            <CardHeader title="آخر النشاطات" />
            <ActivityList :events="activity" />
        </AppCard>
    </div>

    <div class="mb-5"><PerformancePanel :performance="performance" :hint="`آخر ${performanceDays} يوماً`" /></div>

    <AppCard>
        <CardHeader title="أحدث الطلبات">
            <template #action>
                <AppButton href="/orders" variant="ghost" size="sm"
                    >جميع الطلبات <ArrowLeft :size="14" aria-hidden="true"
                /></AppButton>
            </template>
        </CardHeader>
        <OrdersTable :orders="latest" empty="لا توجد طلبات بعد" />
    </AppCard>
</template>
