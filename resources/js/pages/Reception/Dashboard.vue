<script setup lang="ts">
import { Plus } from 'lucide-vue-next';
import AppButton from '@/components/ui/AppButton.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
</script>

<template>
    <PageHeader title="لوحة الاستقبال" description="إنشاء طلبات الطباعة ومتابعة ما وصلت إليه">
        <template #actions>
            <AppButton href="/orders/create"><Plus :size="16" aria-hidden="true" /> طلب جديد</AppButton>
        </template>
    </PageHeader>
    <p class="rounded-xl border border-dashed border-line bg-white p-8 text-center text-sm text-slate-500">
        تُبنى محتويات هذه اللوحة في الخطوات القادمة.
    </p>
</template>
