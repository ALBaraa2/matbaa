<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

defineProps<{ title: string; description?: string }>();
</script>

<template>
    <Head :title="title" />
    <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
        <div>
            <h1 class="text-xl font-bold text-navy-900">{{ title }}</h1>
            <p v-if="description" class="mt-1 text-sm text-slate-500">{{ description }}</p>
        </div>
        <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2 print:hidden">
            <slot name="actions" />
        </div>
    </div>
</template>
