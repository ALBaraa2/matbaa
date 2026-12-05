<script setup lang="ts">
defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <div class="flex min-h-screen items-center justify-center px-6">
        <main class="flex items-center gap-4 text-slate-500">
            <span class="border-e border-line pe-4 text-lg font-medium text-navy-900">{{ error.status }}</span>
            <p class="text-sm">{{ error.message }}</p>
        </main>
    </div>
</template>
