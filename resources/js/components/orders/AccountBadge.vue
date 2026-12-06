<script setup lang="ts">
import { accountStatusLabels } from '@/lib/labels';
import type { AccountStatus } from '@/types';

defineProps<{ status: AccountStatus }>();

const styles: Record<AccountStatus, string> = {
    paid: 'text-emerald-800 border-emerald-300',
    on_account: 'text-amber-800 border-amber-300',
};
</script>

<!-- Outlined, unlike the filled order badge, so the two statuses read as separate things. -->
<template>
    <span
        class="inline-flex rounded-md border bg-white px-2 py-0.5 text-xs font-medium whitespace-nowrap"
        :class="styles[status]"
    >
        {{ accountStatusLabels[status] }}
    </span>
</template>
