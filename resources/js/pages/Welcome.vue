<script setup lang="ts">
defineProps<{
    laravelVersion: string;
}>();
</script>

<template>
    <main class="flex min-h-screen items-center justify-center p-4">
        <div class="text-center">
            <h1 class="text-2xl font-bold text-navy-900">نظام إدارة المطبعة</h1>
            <p class="mt-2 text-sm text-slate-500">
                Laravel for Go <span class="ltr-num">{{ laravelVersion }}</span> · Vue
            </p>
        </div>
    </main>
</template>
