<script setup lang="ts">
import { ArrowLeft, CalendarDays, Clock, ExternalLink, PackageCheck, Plus, Printer } from 'lucide-vue-next';
import OrdersTable from '@/components/orders/OrdersTable.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import StatCard from '@/components/ui/StatCard.vue';
import type { Order } from '@/types';

defineProps<{
    stats: { today: number; pending: number; in_progress: number; external_waiting: number; ready: number };
    latest: Order[];
}>();
</script>

<template>
    <PageHeader title="لوحة الاستقبال" description="إنشاء طلبات الطباعة ومتابعة ما وصلت إليه">
        <template #actions>
            <AppButton href="/orders/create"><Plus :size="16" aria-hidden="true" /> طلب جديد</AppButton>
        </template>
    </PageHeader>

    <div class="mb-6 grid grid-cols-2 gap-4 xl:grid-cols-5">
        <StatCard label="طلبات اليوم" :value="stats.today" :icon="CalendarDays" />
        <StatCard label="بانتظار التنفيذ" :value="stats.pending" :icon="Clock" />
        <StatCard label="قيد التنفيذ" :value="stats.in_progress" :icon="Printer" />
        <StatCard label="طباعة خارجية بانتظار الوصول" :value="stats.external_waiting" :icon="ExternalLink" />
        <StatCard label="جاهزة للتسليم" :value="stats.ready" :icon="PackageCheck" />
    </div>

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
