<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';

const props = defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();

const messages: Record<number, string> = {
    403: 'لا تملك صلاحية القيام بهذا الإجراء.',
    404: 'لم يتم العثور على هذه الصفحة.',
    419: 'انتهت صلاحية الصفحة. حدّث الصفحة وحاول مرة أخرى.',
    429: 'طلبات كثيرة. حاول مرة أخرى بعد قليل.',
    500: 'حدث خطأ غير متوقع في الخادم.',
    503: 'النظام تحت الصيانة. حاول لاحقاً.',
};

const message = computed(() => messages[props.error.status] ?? props.error.message);
</script>

<template>
    <Head :title="String(error.status)" />
    <div class="flex min-h-[60vh] items-center justify-center px-6">
        <main class="text-center">
            <p class="flex items-center justify-center gap-4 text-slate-500">
                <span class="ltr-num border-e border-line pe-4 text-lg font-medium text-navy-900">{{
                    error.status
                }}</span>
                <span class="text-sm">{{ message }}</span>
            </p>
            <Link href="/" class="mt-4 inline-block text-sm font-medium text-accent-700 hover:underline"
                >العودة إلى الصفحة الرئيسية</Link
            >
        </main>
    </div>
</template>
