<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { Ban, CheckCircle2, HandHelping, Lock, PackageCheck, PackageOpen, Play, Wallet } from 'lucide-vue-next';
import { computed, ref } from 'vue';
import ConfirmDeliveryDialog from '@/components/orders/ConfirmDeliveryDialog.vue';
import SettleAccountDialog from '@/components/orders/SettleAccountDialog.vue';
import AppButton from '@/components/ui/AppButton.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import type { Order } from '@/types';

const props = withDefaults(defineProps<{ order: Order; canCancel: boolean; canSettle?: boolean }>(), {
    canSettle: false,
});

const page = usePage();
const user = computed(() => page.props.auth.user);
const role = computed(() => user.value?.role);
const delivering = ref(false);
const cancelling = ref(false);
const settling = ref(false);
const busy = ref(false);

const heldByOtherOperator = computed(
    () => props.order.status === 'in_progress' && props.order.operator_id !== user.value?.id,
);
const receivedByMe = computed(() => props.order.received_for_delivery_by === user.value?.id);

function run(step: string, onFinish?: () => void) {
    router.post(
        `/orders/${props.order.number}/${step}`,
        {},
        {
            preserveScroll: true,
            onStart: () => (busy.value = true),
            onFinish: () => {
                busy.value = false;
                onFinish?.();
            },
        },
    );
}
</script>

<template>
    <template v-if="role === 'operator'">
        <AppButton v-if="order.status === 'pending'" variant="accent" :disabled="busy" @click="run('start')">
            <Play :size="15" aria-hidden="true" /> استلام وبدء التنفيذ
        </AppButton>
        <AppButton
            v-else-if="order.status === 'in_progress' && !heldByOtherOperator"
            variant="success"
            :disabled="busy"
            @click="run('completion')"
        >
            <CheckCircle2 :size="15" aria-hidden="true" /> إنهاء التنفيذ
        </AppButton>
        <span
            v-else-if="heldByOtherOperator"
            class="inline-flex items-center gap-1.5 rounded-lg bg-slate-100 px-3 py-2 text-sm text-slate-600"
        >
            <Lock :size="14" aria-hidden="true" /> يعمل عليه {{ order.operator?.name }}
        </span>
    </template>

    <template v-if="role === 'delivery'">
        <AppButton
            v-if="order.status === 'external_waiting'"
            variant="secondary"
            :disabled="busy"
            @click="run('arrival')"
        >
            <PackageOpen :size="15" aria-hidden="true" /> تسجيل وصول المطبوعات
        </AppButton>
        <AppButton
            v-else-if="order.status === 'external_arrived'"
            variant="accent"
            :disabled="busy"
            @click="run('external-pickup')"
        >
            <HandHelping :size="15" aria-hidden="true" /> استلام المطبوعات
        </AppButton>
        <AppButton
            v-else-if="order.status === 'ready' && !order.received_for_delivery_by"
            variant="accent"
            :disabled="busy"
            @click="run('pickup')"
        >
            <HandHelping :size="15" aria-hidden="true" /> استلام للتسليم
        </AppButton>
        <AppButton v-else-if="order.status === 'ready' && receivedByMe" variant="success" @click="delivering = true">
            <PackageCheck :size="15" aria-hidden="true" /> تأكيد التسليم
        </AppButton>
        <span
            v-else-if="order.status === 'ready' && order.received_for_delivery_by"
            class="inline-flex items-center gap-1.5 rounded-lg bg-slate-100 px-3 py-2 text-sm text-slate-600"
        >
            <Lock :size="14" aria-hidden="true" /> لدى {{ order.receiver?.name }}
        </span>
    </template>

    <AppButton v-if="canSettle" variant="accent" @click="settling = true">
        <Wallet :size="15" aria-hidden="true" /> تسوية الحساب
    </AppButton>
    <SettleAccountDialog v-if="canSettle" v-model:open="settling" :order="order" />

    <AppButton v-if="canCancel" variant="danger" @click="cancelling = true">
        <Ban :size="15" aria-hidden="true" /> إلغاء الطلب
    </AppButton>

    <ConfirmDeliveryDialog v-if="role === 'delivery'" v-model:open="delivering" :order="order" />
    <ConfirmDialog
        v-model:open="cancelling"
        title="إلغاء الطلب؟"
        confirm-label="إلغاء الطلب"
        danger
        :processing="busy"
        @confirm="run('cancellation', () => (cancelling = false))"
    >
        سيخرج الطلب <span class="ltr-num font-medium">{{ order.number }}</span> من قوائم العمل، ولا يمكن التراجع عن
        الإلغاء.
    </ConfirmDialog>
</template>
