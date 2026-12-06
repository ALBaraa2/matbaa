<script setup lang="ts">
import { Menu } from 'lucide-vue-next';
import UserMenu from '@/components/layout/UserMenu.vue';
import { formatDate } from '@/lib/format';
import type { AuthUser } from '@/types';

defineProps<{ user: AuthUser }>();
const emit = defineEmits<{ openMenu: [] }>();

const today = formatDate(new Date().toISOString());
</script>

<template>
    <header
        class="sticky top-0 z-20 flex h-16 items-center gap-3 border-b border-line bg-white px-4 lg:px-7 print:hidden"
    >
        <button
            type="button"
            aria-label="فتح القائمة"
            class="rounded-lg p-2 text-slate-600 hover:bg-slate-100 lg:hidden"
            @click="emit('openMenu')"
        >
            <Menu :size="20" aria-hidden="true" />
        </button>
        <p class="hidden text-sm text-slate-500 sm:block">{{ today }}</p>
        <div class="ms-auto">
            <UserMenu :user="user" />
        </div>
    </header>
</template>
