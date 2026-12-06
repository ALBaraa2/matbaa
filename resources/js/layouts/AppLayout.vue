<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import AppHeader from '@/components/layout/AppHeader.vue';
import AppSidebar from '@/components/layout/AppSidebar.vue';
import FlashToast from '@/components/ui/FlashToast.vue';

const page = usePage();
const user = computed(() => page.props.auth.user);
const menuOpen = ref(false);

watch(
    () => page.url,
    () => {
        menuOpen.value = false;
        window.scrollTo(0, 0);
    },
);
</script>

<template>
    <div v-if="user" class="min-h-screen lg:flex">
        <AppSidebar :user="user" :open="menuOpen" @close="menuOpen = false" />
        <div class="flex min-w-0 flex-1 flex-col">
            <AppHeader :user="user" @open-menu="menuOpen = true" />
            <main class="mx-auto w-full max-w-[1400px] flex-1 p-4 lg:p-7 print:p-0">
                <slot />
            </main>
        </div>
    </div>
    <FlashToast />
</template>
