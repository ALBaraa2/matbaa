<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { Printer, X } from 'lucide-vue-next';
import { computed } from 'vue';
import { activeHref, navByRole } from '@/lib/navigation';
import type { AuthUser } from '@/types';

const props = defineProps<{ user: AuthUser; open: boolean }>();
const emit = defineEmits<{ close: [] }>();

const page = usePage();
const items = computed(() => navByRole[props.user.role]);
const active = computed(() => activeHref(items.value, page.url));
</script>

<template>
    <div v-if="open" class="fixed inset-0 z-30 bg-navy-950/40 lg:hidden" aria-hidden="true" @click="emit('close')" />
    <aside
        class="fixed inset-y-0 start-0 z-40 flex w-64 shrink-0 flex-col bg-navy-900 text-white transition-transform lg:sticky lg:top-0 lg:h-screen lg:translate-x-0 print:hidden"
        :class="open ? 'translate-x-0' : 'translate-x-full'"
    >
        <div class="flex h-16 items-center gap-3 border-b border-white/10 px-5">
            <span class="flex size-9 items-center justify-center rounded-lg bg-white/10">
                <Printer :size="19" aria-hidden="true" />
            </span>
            <div class="min-w-0 flex-1">
                <p class="text-sm font-semibold">{{ page.props.name }}</p>
                <p class="text-xs text-navy-200">من الاستلام إلى التسليم</p>
            </div>
            <button
                type="button"
                aria-label="إغلاق القائمة"
                class="rounded p-1 text-navy-200 hover:text-white lg:hidden"
                @click="emit('close')"
            >
                <X :size="18" aria-hidden="true" />
            </button>
        </div>

        <nav class="flex-1 space-y-1 overflow-y-auto p-3" aria-label="القائمة الرئيسية">
            <Link
                v-for="item in items"
                :key="item.href"
                :href="item.href"
                :aria-current="item.href === active ? 'page' : undefined"
                class="flex h-10 items-center gap-3 rounded-lg px-3 text-sm transition-colors"
                :class="
                    item.href === active
                        ? 'bg-white/12 font-medium text-white'
                        : 'text-navy-200 hover:bg-white/6 hover:text-white'
                "
            >
                <component :is="item.icon" :size="17" aria-hidden="true" />
                {{ item.label }}
            </Link>
        </nav>
    </aside>
</template>
