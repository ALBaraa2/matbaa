<script setup lang="ts">
import { ref, watch } from 'vue';
import AppButton from '@/components/ui/AppButton.vue';

const open = defineModel<boolean>('open', { required: true });

defineProps<{ title: string; confirmLabel: string; danger?: boolean; processing?: boolean }>();
const emit = defineEmits<{ confirm: [] }>();

const dialog = ref<HTMLDialogElement>();

watch(
    open,
    (isOpen) => {
        const el = dialog.value;
        if (!el) return;
        if (isOpen && !el.open) el.showModal();
        if (!isOpen && el.open) el.close();
    },
    { flush: 'post' },
);
</script>

<template>
    <dialog
        ref="dialog"
        class="m-auto w-[min(28rem,calc(100vw-2rem))] rounded-xl bg-white p-0 text-slate-800 shadow-xl"
        @close="open = false"
    >
        <div class="p-5">
            <h2 class="text-base font-semibold text-navy-900">{{ title }}</h2>
            <div class="mt-2 text-sm leading-6 text-slate-600"><slot /></div>
        </div>
        <div class="flex justify-end gap-2 border-t border-line px-5 py-3">
            <AppButton variant="secondary" @click="open = false">تراجع</AppButton>
            <AppButton :variant="danger ? 'danger' : 'primary'" :disabled="processing" @click="emit('confirm')">
                {{ confirmLabel }}
            </AppButton>
        </div>
    </dialog>
</template>
