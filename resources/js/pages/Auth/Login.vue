<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3';
import { Printer } from 'lucide-vue-next';
import FlashToast from '@/components/ui/FlashToast.vue';

const form = useForm({
    username: '',
    password: '',
    remember: false,
});

function submit() {
    form.post('/login', { onFinish: () => form.reset('password') });
}
</script>

<template>
    <Head title="تسجيل الدخول" />
    <main class="flex min-h-screen items-center justify-center p-4">
        <div class="w-full max-w-sm">
            <div class="mb-8 text-center">
                <span class="mx-auto flex size-12 items-center justify-center rounded-xl bg-navy-900 text-white">
                    <Printer :size="24" aria-hidden="true" />
                </span>
                <h1 class="mt-4 text-2xl font-bold text-navy-900">نظام إدارة المطبعة</h1>
                <p class="mt-2 text-sm text-slate-500">سجّل الدخول باسم المستخدم وكلمة المرور</p>
            </div>

            <form class="space-y-4 rounded-xl border border-line bg-white p-6" novalidate @submit.prevent="submit">
                <div>
                    <label for="username" class="mb-1.5 block text-[13px] font-medium text-slate-700"
                        >اسم المستخدم</label
                    >
                    <input
                        id="username"
                        v-model="form.username"
                        type="text"
                        dir="ltr"
                        autocomplete="username"
                        autofocus
                        class="h-11 w-full rounded-lg border border-line px-3 text-end text-sm focus:border-navy-700"
                        :aria-invalid="form.errors.username ? true : undefined"
                        aria-describedby="username-error"
                    />
                    <p v-if="form.errors.username" id="username-error" role="alert" class="mt-1.5 text-xs text-red-700">
                        {{ form.errors.username }}
                    </p>
                </div>

                <div>
                    <label for="password" class="mb-1.5 block text-[13px] font-medium text-slate-700"
                        >كلمة المرور</label
                    >
                    <input
                        id="password"
                        v-model="form.password"
                        type="password"
                        dir="ltr"
                        autocomplete="current-password"
                        class="h-11 w-full rounded-lg border border-line px-3 text-end text-sm focus:border-navy-700"
                        :aria-invalid="form.errors.password ? true : undefined"
                        aria-describedby="password-error"
                    />
                    <p v-if="form.errors.password" id="password-error" role="alert" class="mt-1.5 text-xs text-red-700">
                        {{ form.errors.password }}
                    </p>
                </div>

                <label class="flex items-center gap-2 text-sm text-slate-700">
                    <input v-model="form.remember" type="checkbox" class="size-4 rounded border-line" />
                    تذكّرني على هذا الجهاز
                </label>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="h-11 w-full rounded-lg bg-navy-900 text-sm font-semibold text-white hover:bg-navy-800 disabled:opacity-60"
                >
                    دخول
                </button>
            </form>
        </div>
        <FlashToast />
    </main>
</template>
