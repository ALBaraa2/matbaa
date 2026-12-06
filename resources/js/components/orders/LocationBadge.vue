<script setup lang="ts">
import { Building2, ExternalLink } from 'lucide-vue-next';
import { printLocationLabels } from '@/lib/labels';
import type { PrintLocation } from '@/types';

defineProps<{ location: PrintLocation }>();
</script>

<template>
    <span
        class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium whitespace-nowrap"
        :class="location === 'external' ? 'bg-violet-100 text-violet-800' : 'bg-navy-50 text-navy-800'"
    >
        <ExternalLink v-if="location === 'external'" :size="12" aria-hidden="true" />
        <Building2 v-else :size="12" aria-hidden="true" />
        {{ printLocationLabels[location] }}
    </span>
</template>
