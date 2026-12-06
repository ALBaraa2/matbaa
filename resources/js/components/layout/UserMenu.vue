<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronDown, KeyRound, LogOut, UserRound } from 'lucide-vue-next';
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { roleLabels } from '@/lib/labels';
import type { AuthUser } from '@/types';

defineProps<{ user: AuthUser }>();

const open = ref(false);
const root = ref<HTMLElement>();

function onPointer(event: PointerEvent) {
    if (!root.value?.contains(event.target as Node)) open.value = false;
}

function onKey(event: KeyboardEvent) {
    if (event.key === 'Escape') open.value = false;
}

onMounted(() => {
    document.addEventListener('pointerdown', onPointer);
    document.addEventListener('keydown', onKey);
});
onBeforeUnmount(() => {
    document.removeEventListener('pointerdown', onPointer);
    document.removeEventListener('keydown', onKey);
});
</script>

<template>
    <div ref="root" class="relative">
        <button
            type="button"
            :aria-expanded="open"
            aria-haspopup="menu"
            class="flex h-10 items-center gap-2 rounded-lg border border-line bg-white px-3 text-sm hover:bg-slate-50"
            @click="open = !open"
        >
            <UserRound :size="16" class="text-slate-500" aria-hidden="true" />
            <span class="font-medium text-slate-700">{{ user.name }}</span>
            <span class="hidden text-slate-400 sm:inline">·</span>
            <span class="hidden text-slate-500 sm:inline">{{ roleLabels[user.role] }}</span>
            <ChevronDown :size="15" class="text-slate-400" aria-hidden="true" />
        </button>

        <div
            v-if="open"
            role="menu"
            class="absolute end-0 top-12 z-30 w-60 rounded-xl border border-line bg-white p-1.5 shadow-lg"
        >
            <p class="px-2.5 pt-1 pb-1.5 text-xs text-slate-500">
                تسجيل الدخول باسم <span class="ltr-num font-medium text-slate-700">{{ user.username }}</span>
            </p>
            <Link
                href="/password"
                role="menuitem"
                class="flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-sm text-slate-700 hover:bg-slate-50"
                @click="open = false"
            >
                <KeyRound :size="15" aria-hidden="true" /> تغيير كلمة المرور
            </Link>
            <div class="my-1 border-t border-line" />
            <Link
                href="/logout"
                method="post"
                as="button"
                role="menuitem"
                class="flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-sm text-red-700 hover:bg-red-50"
            >
                <LogOut :size="15" class="rotate-180" aria-hidden="true" /> تسجيل الخروج
            </Link>
        </div>
    </div>
</template>
