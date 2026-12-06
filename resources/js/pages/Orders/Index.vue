<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { Plus, Search } from 'lucide-vue-next';
import { computed, reactive, watch } from 'vue';
import OrdersTable from '@/components/orders/OrdersTable.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import PaginationLinks from '@/components/ui/PaginationLinks.vue';
import { accountStatusLabels, printLocationLabels, priorityLabels, statusLabels } from '@/lib/labels';
import { canViewAccount } from '@/lib/orders';
import { controlClass } from '@/lib/ui';
import type { Order, OrderStatus, Paginated } from '@/types';

const props = defineProps<{
    orders: Paginated<Order>;
    filters: { q: string; status: string; priority: string; print_location: string; account_status: string };
}>();

const page = usePage();
const role = computed(() => page.props.auth.user?.role);
const isPrintingStaff = computed(() => role.value === 'operator');
const statusOptions = computed(() =>
    (Object.keys(statusLabels) as OrderStatus[]).filter((s) => !isPrintingStaff.value || !s.startsWith('external_')),
);

const filters = reactive({ ...props.filters });
let searchTimer: ReturnType<typeof setTimeout> | undefined;

function apply() {
    const query = Object.fromEntries(Object.entries(filters).filter(([, value]) => value !== '' && value != null));
    router.get('/orders', query, { preserveState: true, preserveScroll: true, replace: true });
}

watch(() => [filters.status, filters.priority, filters.print_location, filters.account_status], apply);
watch(
    () => filters.q,
    () => {
        clearTimeout(searchTimer);
        searchTimer = setTimeout(apply, 300);
    },
);

const selectClass = `${controlClass.replace('w-full ', '')} h-10 w-auto min-w-40`;
</script>

<template>
    <PageHeader title="جميع الطلبات" :description="`${orders.total} طلب`">
        <template v-if="role === 'receptionist'" #actions>
            <AppButton href="/orders/create"><Plus :size="16" aria-hidden="true" /> طلب جديد</AppButton>
        </template>
    </PageHeader>

    <AppCard>
        <div class="flex flex-wrap items-center gap-3 border-b border-line p-4">
            <div class="relative min-w-60 flex-1">
                <Search
                    :size="16"
                    class="pointer-events-none absolute start-3 top-3 text-slate-400"
                    aria-hidden="true"
                />
                <input
                    v-model="filters.q"
                    type="search"
                    aria-label="بحث في الطلبات"
                    placeholder="بحث برقم الطلب أو الزبون أو رقم التواصل"
                    :class="[controlClass, 'h-10 ps-9']"
                />
            </div>
            <select v-model="filters.status" aria-label="تصفية حسب حالة الطلب" :class="selectClass">
                <option value="">كل حالات الطلب</option>
                <option v-for="status in statusOptions" :key="status" :value="status">
                    {{ statusLabels[status] }}
                </option>
            </select>
            <select v-model="filters.priority" aria-label="تصفية حسب الأولوية" :class="selectClass">
                <option value="">كل الأولويات</option>
                <option v-for="(label, value) in priorityLabels" :key="value" :value="value">{{ label }}</option>
            </select>
            <select
                v-if="!isPrintingStaff"
                v-model="filters.print_location"
                aria-label="تصفية حسب مكان الطباعة"
                :class="selectClass"
            >
                <option value="">كل أماكن الطباعة</option>
                <option v-for="(label, value) in printLocationLabels" :key="value" :value="value">{{ label }}</option>
            </select>
            <select
                v-if="canViewAccount(role)"
                v-model="filters.account_status"
                aria-label="تصفية حسب حالة الحساب"
                :class="selectClass"
            >
                <option value="">كل حالات الحساب</option>
                <option v-for="(label, value) in accountStatusLabels" :key="value" :value="value">{{ label }}</option>
                <option value="unsettled">مرحّل وبانتظار التسوية</option>
            </select>
        </div>
        <OrdersTable :orders="orders.data" empty="لا توجد طلبات مطابقة للبحث" />
        <PaginationLinks :page="orders" />
    </AppCard>
</template>
