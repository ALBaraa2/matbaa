<script setup lang="ts">
import { Download, Eye, FileText } from 'lucide-vue-next';
import { buttonClass } from '@/lib/ui';
import { formatFileSize } from '@/lib/format';
import type { Attachment } from '@/types';

defineProps<{ attachment?: Attachment; orderNumber: string }>();
</script>

<template>
    <p v-if="!attachment" class="text-sm text-slate-500">لا يوجد ملف مرفق</p>
    <div v-else class="flex flex-wrap items-center gap-3 rounded-lg border border-line bg-slate-50/60 p-3">
        <span
            class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-white text-navy-700 ring-1 ring-line"
        >
            <FileText :size="18" aria-hidden="true" />
        </span>
        <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-medium text-slate-800">{{ attachment.original_name }}</p>
            <p class="text-xs text-slate-500">{{ formatFileSize(attachment.size) }}</p>
        </div>
        <div class="flex gap-2">
            <a
                :href="`/orders/${orderNumber}/attachment`"
                target="_blank"
                rel="noopener"
                :class="buttonClass('secondary', 'sm')"
            >
                <Eye :size="14" aria-hidden="true" /> عرض
            </a>
            <a :href="`/orders/${orderNumber}/attachment?download=1`" :class="buttonClass('secondary', 'sm')">
                <Download :size="14" aria-hidden="true" /> تنزيل
            </a>
        </div>
    </div>
</template>
