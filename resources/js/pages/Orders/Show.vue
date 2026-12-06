<script setup lang="ts">
import { Head, router, usePage } from '@inertiajs/vue3';
import { ArrowRight, StickyNote } from 'lucide-vue-next';
import { computed } from 'vue';
import AccountBadge from '@/components/orders/AccountBadge.vue';
import AttachmentCard from '@/components/orders/AttachmentCard.vue';
import OrderActions from '@/components/orders/OrderActions.vue';
import LocationBadge from '@/components/orders/LocationBadge.vue';
import OrderTimeline from '@/components/orders/OrderTimeline.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import StatusBadge from '@/components/orders/StatusBadge.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import { formatDateTime } from '@/lib/format';
import { paymentMethodLabels, printTypeLabels } from '@/lib/labels';
import { canViewAccount } from '@/lib/orders';
import { formatDuration } from '@/lib/tracking';
import type { Durations, Order } from '@/types';

const props = defineProps<{ order: Order; durations: Durations; canCancel: boolean; canSettle: boolean }>();

const page = usePage();
const showAccount = computed(() => canViewAccount(page.props.auth.user?.role));
const isExternal = computed(() => props.order.print_location === 'external');
const clerk = computed(() => props.order.deliverer ?? props.order.receiver);

const durationRows = computed(() =>
    isExternal.value
        ? [
              { label: 'من تسجيل الطلب حتى استلام المطبوعات', value: props.durations.to_external_receipt },
              { label: 'من استلام المطبوعات حتى تسليم الزبون', value: props.durations.to_customer },
          ]
        : [
              { label: 'من تسجيل الطلب حتى استلام موظف الطباعة', value: props.durations.to_printing },
              { label: 'مدة تنفيذ الطباعة', value: props.durations.printing },
              { label: 'من انتهاء الطباعة حتى استلام موظف التسليم', value: props.durations.to_delivery_clerk },
              { label: 'من استلام موظف التسليم حتى تسليم الزبون', value: props.durations.to_customer },
          ],
);

function back() {
    if (window.history.length > 1) {
        window.history.back();
    } else {
        router.visit('/orders');
    }
}
</script>

<template>
    <Head :title="order.number" />

    <AppButton variant="ghost" size="sm" class="-ms-3 mb-2" @click="back">
        <ArrowRight :size="14" aria-hidden="true" /> رجوع
    </AppButton>

    <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
        <div>
            <p class="text-xs text-slate-500">رقم الطلب</p>
            <h1 class="ltr-num mt-0.5 text-2xl font-bold text-navy-900">{{ order.number }}</h1>
            <div class="mt-2 flex flex-wrap items-center gap-2">
                <PriorityBadge :priority="order.priority" />
                <LocationBadge :location="order.print_location" />
                <StatusBadge :status="order.status" />
                <AccountBadge
                    v-if="showAccount && order.account_status"
                    :status="order.account_status"
                    :settled="!!order.settled_at"
                />
            </div>
        </div>
        <div class="flex flex-wrap items-center gap-2 print:hidden">
            <OrderActions :order="order" :can-cancel="canCancel" :can-settle="canSettle" />
        </div>
    </div>

    <div class="grid items-start gap-5 xl:grid-cols-[1fr_22rem]">
        <div class="space-y-5">
            <AppCard>
                <CardHeader title="مواصفات الطباعة" />
                <dl class="grid gap-5 p-5 sm:grid-cols-2 lg:grid-cols-3">
                    <div class="sm:col-span-2 lg:col-span-3">
                        <dt class="text-xs text-slate-500">وصف الطباعة</dt>
                        <dd class="mt-1 text-sm font-medium text-slate-800">{{ order.description }}</dd>
                    </div>
                    <div>
                        <dt class="text-xs text-slate-500">مكان تنفيذ الطباعة</dt>
                        <dd class="mt-1"><LocationBadge :location="order.print_location" /></dd>
                    </div>
                    <div>
                        <dt class="text-xs text-slate-500">نوع الطباعة</dt>
                        <dd class="mt-1 text-sm font-medium text-slate-800">{{ printTypeLabels[order.print_type] }}</dd>
                    </div>
                    <div>
                        <dt class="text-xs text-slate-500">نوع الورق</dt>
                        <dd class="mt-1 text-sm font-medium text-slate-800">{{ order.paper_type }}</dd>
                    </div>
                    <div>
                        <dt class="text-xs text-slate-500">الصفحات × النسخ</dt>
                        <dd class="mt-1 text-sm font-medium text-slate-800">
                            <span class="ltr-num">{{ order.pages }} × {{ order.copies }}</span>
                            <span class="ms-2 text-xs font-normal text-slate-500">
                                (<span class="ltr-num">{{ (order.pages * order.copies).toLocaleString('en-US') }}</span>
                                صفحة)
                            </span>
                        </dd>
                    </div>
                    <div class="sm:col-span-2 lg:col-span-3">
                        <dt class="text-xs text-slate-500">مواصفات إضافية</dt>
                        <dd class="mt-1 text-sm font-medium text-slate-800">
                            {{ order.specs || ''
                            }}<span v-if="!order.specs" class="font-normal text-slate-400">لا يوجد</span>
                        </dd>
                    </div>
                </dl>
                <div
                    v-if="order.notes"
                    class="mx-5 mb-5 flex gap-2 rounded-lg bg-amber-50 px-3 py-2.5 text-sm text-amber-950"
                >
                    <StickyNote :size="16" class="mt-0.5 shrink-0" aria-hidden="true" />
                    <p>{{ order.notes }}</p>
                </div>
            </AppCard>

            <AppCard>
                <CardHeader title="المدد الزمنية" hint="تُحسب تلقائياً من أوقات مراحل الطلب" />
                <dl class="grid gap-5 p-5 sm:grid-cols-2 lg:grid-cols-3">
                    <div v-for="row in durationRows" :key="row.label">
                        <dt class="text-xs text-slate-500">{{ row.label }}</dt>
                        <dd class="mt-1 text-sm font-medium text-slate-800">
                            <template v-if="row.value !== null">{{ formatDuration(row.value) }}</template>
                            <span v-else class="font-normal text-slate-400">لم تكتمل بعد</span>
                        </dd>
                    </div>
                    <div>
                        <dt class="text-xs text-slate-500">الإجمالي من تسجيل الطلب حتى التسليم</dt>
                        <dd class="mt-1 text-sm font-medium text-navy-900">
                            <template v-if="durations.total !== null">{{ formatDuration(durations.total) }}</template>
                            <span v-else class="font-normal text-slate-400">لم تكتمل بعد</span>
                        </dd>
                    </div>
                </dl>
            </AppCard>

            <AppCard>
                <CardHeader title="الملف المرفق" />
                <div class="p-5">
                    <AttachmentCard :attachment="order.attachment" :order-number="order.number" />
                </div>
            </AppCard>

            <div class="grid gap-5 lg:grid-cols-2">
                <AppCard>
                    <CardHeader title="بيانات الزبون" />
                    <dl class="grid gap-5 p-5">
                        <div>
                            <dt class="text-xs text-slate-500">الاسم</dt>
                            <dd class="mt-1 text-sm font-medium text-slate-800">{{ order.customer?.name }}</dd>
                        </div>
                        <div>
                            <dt class="text-xs text-slate-500">رقم التواصل</dt>
                            <dd class="ltr-num mt-1 text-sm font-medium text-slate-800">{{ order.customer?.phone }}</dd>
                        </div>
                    </dl>
                </AppCard>
                <AppCard>
                    <CardHeader title="الموظفون المسؤولون" />
                    <dl class="grid gap-5 p-5">
                        <div>
                            <dt class="text-xs text-slate-500">موظف الاستقبال</dt>
                            <dd class="mt-1 text-sm font-medium text-slate-800">{{ order.creator?.name }}</dd>
                        </div>
                        <div>
                            <dt class="text-xs text-slate-500">موظف التنفيذ</dt>
                            <dd class="mt-1 text-sm font-medium text-slate-800">
                                <template v-if="isExternal">جهة خارجية</template>
                                <template v-else-if="order.operator">{{ order.operator.name }}</template>
                                <span v-else class="font-normal text-slate-400">لم يُحدد بعد</span>
                            </dd>
                        </div>
                        <div>
                            <dt class="text-xs text-slate-500">موظف التسليم</dt>
                            <dd class="mt-1 text-sm font-medium text-slate-800">
                                <template v-if="clerk">{{ clerk.name }}</template>
                                <span v-else class="font-normal text-slate-400">لم يُحدد بعد</span>
                            </dd>
                        </div>
                    </dl>
                </AppCard>
            </div>
        </div>

        <div class="space-y-5">
            <AppCard>
                <CardHeader :title="showAccount ? 'معلومات التسليم والحساب' : 'معلومات التسليم'" />
                <dl class="divide-y divide-line px-5 py-2 text-sm">
                    <div class="flex items-center justify-between gap-4 py-2.5">
                        <dt class="shrink-0 text-slate-500">حالة الطلب</dt>
                        <dd><StatusBadge :status="order.status" /></dd>
                    </div>
                    <div v-if="showAccount" class="flex items-center justify-between gap-4 py-2.5">
                        <dt class="shrink-0 text-slate-500">حالة الحساب</dt>
                        <dd>
                            <AccountBadge
                                v-if="order.account_status"
                                :status="order.account_status"
                                :settled="!!order.settled_at"
                            />
                            <span v-else class="text-slate-400">يُحدد عند التسليم</span>
                        </dd>
                    </div>
                    <div
                        v-if="showAccount && order.payment_method"
                        class="flex items-center justify-between gap-4 py-2.5"
                    >
                        <dt class="shrink-0 text-slate-500">طريقة الدفع</dt>
                        <dd class="font-medium text-slate-800">{{ paymentMethodLabels[order.payment_method] }}</dd>
                    </div>
                    <div v-if="showAccount && order.settled_at" class="flex items-center justify-between gap-4 py-2.5">
                        <dt class="shrink-0 text-slate-500">تسوية الحساب</dt>
                        <dd class="text-end font-medium text-slate-800">
                            <template v-if="order.settlement_method"
                                >{{ paymentMethodLabels[order.settlement_method] }} ·
                            </template>
                            {{ formatDateTime(order.settled_at) }}
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-4 py-2.5">
                        <dt class="shrink-0 text-slate-500">موظف التسليم</dt>
                        <dd class="font-medium text-slate-800">
                            <template v-if="clerk">{{ clerk.name }}</template>
                            <span v-else class="font-normal text-slate-400">لم يُسلّم بعد</span>
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-4 py-2.5">
                        <dt class="shrink-0 text-slate-500">تاريخ ووقت التسليم</dt>
                        <dd class="text-end font-medium text-slate-800">
                            <template v-if="order.delivered_at">{{ formatDateTime(order.delivered_at) }}</template>
                            <span v-else class="font-normal text-slate-400">لم يُسلّم بعد</span>
                        </dd>
                    </div>
                </dl>
            </AppCard>
            <AppCard>
                <CardHeader title="السجل الزمني" />
                <div class="p-5">
                    <OrderTimeline :order="order" :show-account="showAccount" />
                </div>
            </AppCard>
        </div>
    </div>
</template>
