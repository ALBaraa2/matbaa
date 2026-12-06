<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import type { Method } from '@inertiajs/core';
import { computed } from 'vue';
import { buttonClass, type ButtonSize, type ButtonVariant } from '@/lib/ui';

const props = withDefaults(
    defineProps<{
        variant?: ButtonVariant;
        size?: ButtonSize;
        href?: string;
        method?: Method;
        type?: 'button' | 'submit';
        disabled?: boolean;
    }>(),
    { variant: 'primary', size: 'md', href: undefined, method: undefined, type: 'button' },
);

const classes = computed(() => buttonClass(props.variant, props.size));
</script>

<template>
    <Link v-if="href" :href="href" :method="method" :as="method && method !== 'get' ? 'button' : 'a'" :class="classes">
        <slot />
    </Link>
    <button v-else :type="type" :disabled="disabled" :class="classes">
        <slot />
    </button>
</template>
