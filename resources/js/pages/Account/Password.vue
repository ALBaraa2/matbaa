<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import AppButton from '@/components/ui/AppButton.vue';
import FormField from '@/components/ui/FormField.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import { controlClass } from '@/lib/ui';

const form = useForm({
    current_password: '',
    password: '',
    password_confirmation: '',
});

const fields = [
    { key: 'current_password', label: 'كلمة المرور الحالية', autocomplete: 'current-password' },
    { key: 'password', label: 'كلمة المرور الجديدة', autocomplete: 'new-password' },
    { key: 'password_confirmation', label: 'تأكيد كلمة المرور الجديدة', autocomplete: 'new-password' },
] as const;

function submit() {
    form.put('/password', { preserveScroll: true, onSuccess: () => form.reset() });
}
</script>

<template>
    <PageHeader
        title="تغيير كلمة المرور"
        description="ثمانية أحرف على الأقل. سيُسجَّل خروجك من الأجهزة الأخرى بعد التغيير."
    />
    <form class="max-w-md space-y-4 rounded-xl border border-line bg-white p-6" novalidate @submit.prevent="submit">
        <FormField
            v-for="field in fields"
            :key="field.key"
            :label="field.label"
            :for="field.key"
            :error="form.errors[field.key]"
        >
            <input
                :id="field.key"
                v-model="form[field.key]"
                type="password"
                dir="ltr"
                :autocomplete="field.autocomplete"
                :class="[controlClass, 'h-10 text-end']"
                :aria-invalid="form.errors[field.key] ? true : undefined"
            />
        </FormField>
        <AppButton type="submit" :disabled="form.processing">حفظ كلمة المرور</AppButton>
    </form>
</template>
