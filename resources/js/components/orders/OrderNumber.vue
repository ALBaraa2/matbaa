<script setup lang="ts">
import { Link } from '@inertiajs/vue3';

defineProps<{ number: string }>();
</script>

<template>
    <Link :href="`/orders/${number}`" class="ltr-num font-medium whitespace-nowrap text-accent-700 hover:underline">
        {{ number }}
    </Link>
</template>
