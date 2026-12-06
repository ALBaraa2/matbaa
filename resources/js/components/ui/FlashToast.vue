<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { CircleCheck, CircleX } from 'lucide-vue-next';
import { ref, watch } from 'vue';

const page = usePage();
const toast = ref<{ kind: 'success' | 'error'; message: string } | null>(null);
let timer: ReturnType<typeof setTimeout> | undefined;

function show(kind: 'success' | 'error', message: unknown) {
    if (typeof message !== 'string' || message === '') return;
    toast.value = { kind, message };
    clearTimeout(timer);
    timer = setTimeout(() => (toast.value = null), 4500);
}

watch(
    () => page.flash.toast ?? page.props.status,
    (message) => show('success', message),
    { immediate: true },
);
watch(
    () => page.flash.error,
    (message) => show('error', message),
    { immediate: true },
);
</script>

<template>
    <div
        aria-live="polite"
        class="pointer-events-none fixed inset-x-0 bottom-5 z-50 flex justify-center px-4 print:hidden"
    >
        <div
            v-if="toast"
            class="flex items-center gap-2 rounded-lg bg-navy-950 px-4 py-2.5 text-sm text-white shadow-lg"
        >
            <CircleCheck
                v-if="toast.kind === 'success'"
                :size="17"
                class="shrink-0 text-emerald-400"
                aria-hidden="true"
            />
            <CircleX v-else :size="17" class="shrink-0 text-red-400" aria-hidden="true" />
            {{ toast.message }}
        </div>
    </div>
</template>
