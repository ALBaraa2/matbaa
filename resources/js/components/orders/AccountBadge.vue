<script setup lang="ts">
import { computed } from 'vue';
import { accountStatusLabels } from '@/lib/labels';
import type { AccountStatus } from '@/types';

const props = defineProps<{ status: AccountStatus; settled?: boolean }>();

const settledAccount = computed(() => props.status === 'on_account' && props.settled);
const style = computed(() =>
    props.status === 'paid' || settledAccount.value
        ? 'text-emerald-800 border-emerald-300'
        : 'text-amber-800 border-amber-300',
);
</script>

<!-- Outlined, unlike the filled order badge, so the two statuses read as separate things. -->
<template>
    <span
        class="inline-flex rounded-md border bg-white px-2 py-0.5 text-xs font-medium whitespace-nowrap"
        :class="style"
    >
        {{ settledAccount ? 'مرحّل — تمت التسوية' : accountStatusLabels[status] }}
    </span>
</template>
