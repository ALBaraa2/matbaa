<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { Banknote, Landmark, Smartphone, Wallet } from 'lucide-vue-next';
import type { Component } from 'vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import { paymentMethodLabels } from '@/lib/labels';
import type { Order, PaymentMethod } from '@/types';

const props = defineProps<{ order: Order }>();
const open = defineModel<boolean>('open', { required: true });

const form = useForm({ payment_method: null as PaymentMethod | null });

const icons: Record<PaymentMethod, Component> = { bank: Landmark, palpay: Wallet, jawwal: Smartphone, cash: Banknote };

function submit() {
    form.post(`/orders/${props.order.number}/settlement`, {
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
        title="تسوية الحساب"
        confirm-label="تأكيد التسوية"
        :processing="form.processing"
        @confirm="submit"
    >
        <div class="space-y-4">
            <p>
                سداد الطلب <span class="ltr-num font-medium">{{ order.number }}</span> المرحّل على حساب
                {{ order.customer?.name }}.
            </p>
            <fieldset>
                <legend class="mb-1.5 text-[13px] font-medium text-slate-700">طريقة الدفع</legend>
                <div class="grid grid-cols-2 gap-2">
                    <label v-for="(label, value) in paymentMethodLabels" :key="value" :class="optionClass">
                        <input
                            v-model="form.payment_method"
                            type="radio"
                            name="settlement_method"
                            :value="value"
                            class="sr-only"
                        />
                        <component :is="icons[value]" :size="16" class="shrink-0" aria-hidden="true" />
                        {{ label }}
                    </label>
                </div>
            </fieldset>
            <p v-if="form.errors.payment_method" role="alert" class="text-xs text-red-700">
                {{ form.errors.payment_method }}
            </p>
        </div>
    </ConfirmDialog>
</template>
