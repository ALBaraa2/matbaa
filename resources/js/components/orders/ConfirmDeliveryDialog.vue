<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { Banknote, BookUser, CircleCheck, Landmark, Smartphone, Wallet } from 'lucide-vue-next';
import type { Component } from 'vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import { paymentMethodLabels } from '@/lib/labels';
import type { AccountStatus, Order, PaymentMethod } from '@/types';

const props = defineProps<{ order: Order }>();
const open = defineModel<boolean>('open', { required: true });

const form = useForm({
    account_status: null as AccountStatus | null,
    payment_method: null as PaymentMethod | null,
});

const accountOptions: { value: AccountStatus; label: string; icon: Component }[] = [
    { value: 'on_account', label: 'ترحيل على الحساب', icon: BookUser },
    { value: 'paid', label: 'تم الدفع', icon: CircleCheck },
];

const methodIcons: Record<PaymentMethod, Component> = {
    bank: Landmark,
    palpay: Wallet,
    jawwal: Smartphone,
    cash: Banknote,
};

function chooseAccount(value: AccountStatus) {
    form.account_status = value;
    if (value === 'on_account') form.payment_method = null;
    form.clearErrors();
}

function submit() {
    form.post(`/orders/${props.order.number}/delivery`, {
        preserveScroll: true,
        onSuccess: () => {
            open.value = false;
            form.reset();
        },
    });
}

const optionClass =
    'flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border border-line px-3 py-2 text-[13px] leading-5 text-slate-700 hover:bg-slate-50 has-checked:border-navy-800 has-checked:bg-navy-50 has-checked:font-medium has-checked:text-navy-900 has-focus-visible:outline-2 has-focus-visible:outline-accent-600';
</script>

<template>
    <ConfirmDialog
        v-model:open="open"
        title="تأكيد تسليم الطلب"
        confirm-label="تأكيد التسليم"
        :processing="form.processing"
        @confirm="submit"
    >
        <div class="space-y-4">
            <p>
                تسليم الطلب <span class="ltr-num font-medium">{{ order.number }}</span> إلى {{ order.customer?.name }}.
            </p>

            <fieldset>
                <legend class="mb-1.5 text-[13px] font-medium text-slate-700">وضع الحساب</legend>
                <div class="grid grid-cols-2 gap-2">
                    <label v-for="option in accountOptions" :key="option.value" :class="optionClass">
                        <input
                            type="radio"
                            name="account_status"
                            class="sr-only"
                            :checked="form.account_status === option.value"
                            @change="chooseAccount(option.value)"
                        />
                        <component :is="option.icon" :size="16" class="shrink-0" aria-hidden="true" />
                        {{ option.label }}
                    </label>
                </div>
            </fieldset>

            <fieldset v-if="form.account_status === 'paid'">
                <legend class="mb-1.5 text-[13px] font-medium text-slate-700">طريقة الدفع</legend>
                <div class="grid grid-cols-2 gap-2">
                    <label v-for="(label, value) in paymentMethodLabels" :key="value" :class="optionClass">
                        <input
                            v-model="form.payment_method"
                            type="radio"
                            name="payment_method"
                            :value="value"
                            class="sr-only"
                        />
                        <component :is="methodIcons[value]" :size="16" class="shrink-0" aria-hidden="true" />
                        {{ label }}
                    </label>
                </div>
            </fieldset>

            <p
                v-if="form.errors.account_status || form.errors.payment_method"
                role="alert"
                class="text-xs text-red-700"
            >
                {{ form.errors.account_status ?? form.errors.payment_method }}
            </p>
        </div>
    </ConfirmDialog>
</template>
