<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { Paperclip, Save, X, Zap } from 'lucide-vue-next';
import { computed, ref, watch } from 'vue';
import LocationBadge from '@/components/orders/LocationBadge.vue';
import PriorityBadge from '@/components/orders/PriorityBadge.vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import CardHeader from '@/components/ui/CardHeader.vue';
import FormField from '@/components/ui/FormField.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import { formatFileSize } from '@/lib/format';
import { paperTypes, printLocationLabels, printTypeLabels, priorityLabels, statusLabels } from '@/lib/labels';
import { controlClass } from '@/lib/ui';
import type { Customer, OrderPriority, PrintLocation, PrintType } from '@/types';

defineProps<{ nextNumber: string }>();

const PHONE = /^0(7[789]|5[96])\d{7}$/;

const form = useForm({
    phone: '',
    customer_name: '',
    description: '',
    print_location: 'internal' as PrintLocation,
    priority: 'normal' as OrderPriority,
    print_type: 'bw' as PrintType,
    paper_type: paperTypes[0],
    pages: '',
    copies: '1',
    specs: '',
    notes: '',
    attachment: null as File | null,
});

const knownCustomer = ref<Customer | null>(null);
const fileInput = ref<HTMLInputElement>();
const totalPages = computed(() => (Number(form.pages) || 0) * (Number(form.copies) || 0));

watch(
    () => form.phone.trim(),
    async (phone) => {
        knownCustomer.value = null;
        if (!PHONE.test(phone)) return;

        const response = await fetch(`/customers/lookup?phone=${encodeURIComponent(phone)}`, {
            headers: { Accept: 'application/json' },
        });
        if (!response.ok || form.phone.trim() !== phone) return;

        const { customer } = (await response.json()) as { customer: Customer | null };
        knownCustomer.value = customer;
        if (customer && !form.customer_name.trim()) form.customer_name = customer.name;
    },
);

function onFile(event: Event) {
    const input = event.target as HTMLInputElement;
    form.attachment = input.files?.[0] ?? null;
    form.clearErrors('attachment');
}

function removeFile() {
    form.attachment = null;
    if (fileInput.value) fileInput.value.value = '';
}

function submit() {
    form.post('/orders', {
        onError: (errors) => document.getElementById(Object.keys(errors)[0])?.focus(),
    });
}

const optionClass =
    'flex cursor-pointer items-start gap-2.5 rounded-lg border border-line p-3 hover:bg-slate-50 has-checked:bg-navy-50 has-focus-visible:outline-2 has-focus-visible:outline-accent-600';
const inputClass = `${controlClass} h-10`;
</script>

<template>
    <PageHeader
        title="طلب طباعة جديد"
        :description="
            form.print_location === 'external'
                ? 'يظهر الطلب مباشرة لدى موظف التسليم لمتابعة وصول المطبوعات'
                : 'يُرسل الطلب إلى قسم التنفيذ مباشرة بعد الحفظ'
        "
    />

    <form class="grid items-start gap-5 xl:grid-cols-[1fr_20rem]" novalidate @submit.prevent="submit">
        <div class="space-y-5">
            <AppCard>
                <CardHeader title="بيانات الزبون" />
                <div class="grid gap-4 p-5 md:grid-cols-2">
                    <FormField
                        label="رقم التواصل"
                        for="phone"
                        required
                        :error="form.errors.phone"
                        :hint="
                            knownCustomer ? `زبون مسجّل: ${knownCustomer.name}` : 'يُكمل اسم الزبون تلقائياً إذا كان مسجلاً'
                        "
                    >
                        <input
                            id="phone"
                            v-model="form.phone"
                            dir="ltr"
                            inputmode="tel"
                            placeholder="0XXXXXXXXX"
                            :class="[inputClass, 'text-end']"
                            :aria-invalid="form.errors.phone ? true : undefined"
                        />
                    </FormField>
                    <FormField label="اسم الزبون" for="customer_name" required :error="form.errors.customer_name">
                        <input
                            id="customer_name"
                            v-model="form.customer_name"
                            :class="inputClass"
                            :aria-invalid="form.errors.customer_name ? true : undefined"
                        />
                    </FormField>
                </div>
            </AppCard>

            <AppCard>
                <CardHeader title="تفاصيل الطباعة" />
                <div class="grid gap-4 p-5 md:grid-cols-2">
                    <FormField
                        label="وصف الطباعة"
                        for="description"
                        required
                        :error="form.errors.description"
                        class="md:col-span-2"
                    >
                        <input
                            id="description"
                            v-model="form.description"
                            placeholder="مثال: بروشور تعريفي بخدمات الشركة"
                            :class="inputClass"
                            :aria-invalid="form.errors.description ? true : undefined"
                        />
                    </FormField>

                    <fieldset class="md:col-span-2">
                        <legend class="mb-1.5 text-[13px] font-medium text-slate-700">مكان تنفيذ الطباعة</legend>
                        <div class="grid gap-2 sm:grid-cols-2">
                            <label :class="[optionClass, 'has-checked:border-navy-800']">
                                <input v-model="form.print_location" type="radio" value="internal" class="mt-1" />
                                <span>
                                    <span class="block text-sm font-medium text-slate-800">{{
                                        printLocationLabels.internal
                                    }}</span>
                                    <span class="mt-0.5 block text-xs text-slate-500"
                                        >ينفذها موظفو الطباعة داخل المطبعة</span
                                    >
                                </span>
                            </label>
                            <label :class="[optionClass, 'has-checked:border-violet-600 has-checked:bg-violet-50']">
                                <input v-model="form.print_location" type="radio" value="external" class="mt-1" />
                                <span>
                                    <span class="block text-sm font-medium text-slate-800">{{
                                        printLocationLabels.external
                                    }}</span>
                                    <span class="mt-0.5 block text-xs text-slate-500"
                                        >لدى جهة خارجية، ويتابع وصولها موظف التسليم</span
                                    >
                                </span>
                            </label>
                        </div>
                    </fieldset>

                    <fieldset class="md:col-span-2">
                        <legend class="mb-1.5 text-[13px] font-medium text-slate-700">أولوية الطلب</legend>
                        <div class="grid gap-2 sm:grid-cols-2">
                            <label :class="[optionClass, 'has-checked:border-navy-800']">
                                <input v-model="form.priority" type="radio" value="normal" class="mt-1" />
                                <span>
                                    <span class="block text-sm font-medium text-slate-800">{{
                                        priorityLabels.normal
                                    }}</span>
                                    <span class="mt-0.5 block text-xs text-slate-500"
                                        >يسير ضمن ترتيب العمل المعتاد</span
                                    >
                                </span>
                            </label>
                            <label :class="[optionClass, 'has-checked:border-red-500 has-checked:bg-red-50']">
                                <input v-model="form.priority" type="radio" value="urgent" class="mt-1" />
                                <span>
                                    <span class="flex items-center gap-1 text-sm font-medium text-red-700">
                                        <Zap :size="13" aria-hidden="true" /> {{ priorityLabels.urgent }}
                                    </span>
                                    <span class="mt-0.5 block text-xs text-slate-500"
                                        >يحتاج إلى إنجاز بأولوية أعلى من الطلبات العادية</span
                                    >
                                </span>
                            </label>
                        </div>
                    </fieldset>

                    <FormField label="نوع الطباعة" for="print_type" required :error="form.errors.print_type">
                        <select id="print_type" v-model="form.print_type" :class="inputClass">
                            <option v-for="(label, value) in printTypeLabels" :key="value" :value="value">
                                {{ label }}
                            </option>
                        </select>
                    </FormField>
                    <FormField label="نوع الورق" for="paper_type" required :error="form.errors.paper_type">
                        <select id="paper_type" v-model="form.paper_type" :class="inputClass">
                            <option v-for="paper in paperTypes" :key="paper" :value="paper">{{ paper }}</option>
                        </select>
                    </FormField>
                    <FormField label="عدد الصفحات" for="pages" required :error="form.errors.pages">
                        <input
                            id="pages"
                            v-model="form.pages"
                            type="number"
                            min="1"
                            :class="inputClass"
                            :aria-invalid="form.errors.pages ? true : undefined"
                        />
                    </FormField>
                    <FormField label="عدد النسخ" for="copies" required :error="form.errors.copies">
                        <input
                            id="copies"
                            v-model="form.copies"
                            type="number"
                            min="1"
                            :class="inputClass"
                            :aria-invalid="form.errors.copies ? true : undefined"
                        />
                    </FormField>
                    <FormField label="مواصفات إضافية" for="specs" :error="form.errors.specs" class="md:col-span-2">
                        <textarea
                            id="specs"
                            v-model="form.specs"
                            rows="3"
                            placeholder="مثال: طباعة على الوجهين، تدبيس من الزاوية"
                            :class="[controlClass, 'py-2 leading-6']"
                        />
                    </FormField>
                </div>
            </AppCard>

            <AppCard>
                <CardHeader title="الملاحظات والمرفقات" />
                <div class="grid gap-4 p-5">
                    <div>
                        <p class="mb-1.5 text-[13px] font-medium text-slate-700">ملف الطباعة (اختياري)</p>
                        <div
                            v-if="form.attachment"
                            class="flex h-10 items-center gap-2 rounded-lg border border-line bg-slate-50 px-3 text-sm"
                        >
                            <Paperclip :size="15" class="shrink-0 text-slate-500" aria-hidden="true" />
                            <span class="min-w-0 flex-1 truncate">{{ form.attachment.name }}</span>
                            <span class="shrink-0 text-xs text-slate-500">{{
                                formatFileSize(form.attachment.size)
                            }}</span>
                            <button
                                type="button"
                                aria-label="إزالة الملف"
                                class="shrink-0 rounded p-0.5 text-slate-500 hover:bg-slate-200"
                                @click="removeFile"
                            >
                                <X :size="14" aria-hidden="true" />
                            </button>
                        </div>
                        <label
                            v-else
                            class="flex h-10 cursor-pointer items-center justify-center gap-2 rounded-lg border border-dashed border-slate-300 bg-white text-sm text-slate-600 hover:bg-slate-50 has-focus-visible:outline-2 has-focus-visible:outline-accent-600"
                        >
                            <Paperclip :size="15" aria-hidden="true" /> اختيار ملف
                            <input id="attachment" ref="fileInput" type="file" class="sr-only" @change="onFile" />
                        </label>
                        <p v-if="form.errors.attachment" role="alert" class="mt-1 text-xs text-red-700">
                            {{ form.errors.attachment }}
                        </p>
                        <p v-else class="mt-1 text-xs text-slate-500">حتى 50 م.ب</p>
                        <progress
                            v-if="form.progress"
                            :value="form.progress.percentage"
                            max="100"
                            class="mt-2 h-1.5 w-full overflow-hidden rounded-full"
                        >
                            {{ form.progress.percentage }}%
                        </progress>
                    </div>
                    <FormField label="تفاصيل إضافية أو ملاحظات" for="notes" :error="form.errors.notes">
                        <textarea id="notes" v-model="form.notes" rows="3" :class="[controlClass, 'py-2 leading-6']" />
                    </FormField>
                </div>
            </AppCard>
        </div>

        <AppCard class="xl:sticky xl:top-24">
            <CardHeader title="ملخص الطلب" />
            <div class="p-5">
                <dl class="divide-y divide-line text-sm">
                    <div class="flex items-center justify-between gap-3 py-2">
                        <dt class="text-slate-500">رقم الطلب المتوقع</dt>
                        <dd class="ltr-num font-medium text-slate-800">{{ nextNumber }}</dd>
                    </div>
                    <div class="flex items-center justify-between gap-3 py-2">
                        <dt class="text-slate-500">الحالة عند الحفظ</dt>
                        <dd class="font-medium text-slate-800">
                            {{ statusLabels[form.print_location === 'external' ? 'external_waiting' : 'pending'] }}
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-3 py-2">
                        <dt class="text-slate-500">مكان الطباعة</dt>
                        <dd><LocationBadge :location="form.print_location" /></dd>
                    </div>
                    <div class="flex items-center justify-between gap-3 py-2">
                        <dt class="text-slate-500">أولوية الطلب</dt>
                        <dd><PriorityBadge :priority="form.priority" /></dd>
                    </div>
                    <div class="flex items-center justify-between gap-3 py-2">
                        <dt class="text-slate-500">إجمالي الصفحات المطبوعة</dt>
                        <dd class="ltr-num font-medium text-slate-800">{{ totalPages.toLocaleString('en-US') }}</dd>
                    </div>
                </dl>
                <AppButton type="submit" class="mt-4 w-full" :disabled="form.processing">
                    <Save :size="16" aria-hidden="true" /> حفظ الطلب
                </AppButton>
                <AppButton href="/reception" variant="secondary" class="mt-2 w-full">إلغاء</AppButton>
            </div>
        </AppCard>
    </form>
</template>
