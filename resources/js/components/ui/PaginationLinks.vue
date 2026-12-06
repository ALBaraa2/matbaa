<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronLeft, ChevronRight } from 'lucide-vue-next';
import { computed } from 'vue';
import type { Paginated } from '@/types';

const props = defineProps<{ page: Paginated<unknown> }>();

// The first and last links are "previous" and "next", drawn here with Arabic labels...
const numbered = computed(() => props.page.links.slice(1, -1));
const linkClass = 'flex h-9 min-w-9 items-center justify-center rounded-lg px-2 text-sm';
</script>

<template>
    <nav
        v-if="page.last_page > 1"
        aria-label="التنقل بين الصفحات"
        class="flex flex-wrap items-center justify-between gap-3 border-t border-line px-5 py-3"
    >
        <p class="text-xs text-slate-500">
            <span class="ltr-num">{{ page.from }}–{{ page.to }}</span> من أصل
            <span class="ltr-num">{{ page.total }}</span>
        </p>
        <div class="flex flex-wrap items-center gap-1">
            <Link
                v-if="page.prev_page_url"
                :href="page.prev_page_url"
                preserve-scroll
                :class="[linkClass, 'gap-1 text-slate-700 hover:bg-slate-100']"
            >
                <ChevronRight :size="15" aria-hidden="true" /> السابق
            </Link>
            <template v-for="(link, index) in numbered" :key="index">
                <Link
                    v-if="link.url"
                    :href="link.url"
                    preserve-scroll
                    :aria-current="link.active ? 'page' : undefined"
                    :class="[
                        linkClass,
                        link.active ? 'bg-navy-900 font-medium text-white' : 'text-slate-700 hover:bg-slate-100',
                    ]"
                >
                    <span class="ltr-num">{{ link.label }}</span>
                </Link>
                <span v-else :class="[linkClass, 'text-slate-400']">…</span>
            </template>
            <Link
                v-if="page.next_page_url"
                :href="page.next_page_url"
                preserve-scroll
                :class="[linkClass, 'gap-1 text-slate-700 hover:bg-slate-100']"
            >
                التالي <ChevronLeft :size="15" aria-hidden="true" />
            </Link>
        </div>
    </nav>
</template>
