<script setup lang="ts">
import { useForm, usePage } from '@inertiajs/vue3';
import { KeyRound, Pencil, UserPlus } from 'lucide-vue-next';
import { ref } from 'vue';
import AppButton from '@/components/ui/AppButton.vue';
import AppCard from '@/components/ui/AppCard.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import DataTable, { type Column } from '@/components/ui/DataTable.vue';
import FormField from '@/components/ui/FormField.vue';
import PageHeader from '@/components/ui/PageHeader.vue';
import { formatDateTime } from '@/lib/format';
import { roleLabels } from '@/lib/labels';
import { controlClass } from '@/lib/ui';
import type { Role } from '@/types';

interface Employee {
    id: number;
    name: string;
    username: string;
    role: Role;
    is_active: boolean;
    last_login_at: string | null;
}

defineProps<{ users: Employee[] }>();

const page = usePage();
const inputClass = `${controlClass} h-10`;

const columns: Column[] = [
    { key: 'name', header: 'الاسم', class: 'whitespace-nowrap' },
    { key: 'username', header: 'اسم المستخدم' },
    { key: 'role', header: 'الدور', class: 'whitespace-nowrap' },
    { key: 'status', header: 'الحالة' },
    { key: 'last_login', header: 'آخر دخول', class: 'whitespace-nowrap text-slate-500' },
    { key: 'actions', header: 'الإجراءات' },
];

const adding = ref(false);
const newUser = useForm({ name: '', username: '', role: 'receptionist' as Role, password: '' });

function addUser() {
    newUser.post('/users', {
        preserveScroll: true,
        onSuccess: () => {
            adding.value = false;
            newUser.reset();
        },
    });
}

const editing = ref<Employee | null>(null);
const editOpen = ref(false);
const editForm = useForm({ name: '', role: 'receptionist' as Role, is_active: true });

function edit(employee: Employee) {
    editing.value = employee;
    editForm.defaults({ name: employee.name, role: employee.role, is_active: employee.is_active });
    editForm.reset();
    editForm.clearErrors();
    editOpen.value = true;
}

function saveEdit() {
    if (!editing.value) return;
    editForm.patch(`/users/${editing.value.id}`, { preserveScroll: true, onSuccess: () => (editOpen.value = false) });
}

const resetting = ref<Employee | null>(null);
const resetOpen = ref(false);
const resetForm = useForm({ password: '' });

function resetPassword(employee: Employee) {
    resetting.value = employee;
    resetForm.reset();
    resetForm.clearErrors();
    resetOpen.value = true;
}

function saveReset() {
    if (!resetting.value) return;
    resetForm.post(`/users/${resetting.value.id}/password-reset`, {
        preserveScroll: true,
        onSuccess: () => {
            resetOpen.value = false;
            resetForm.reset();
        },
    });
}
</script>

<template>
    <PageHeader title="المستخدمون" description="أضف الموظفين وحدّد أدوارهم، وأوقف حساب من ترك العمل">
        <template #actions>
            <AppButton @click="adding = true"><UserPlus :size="16" aria-hidden="true" /> إضافة موظف</AppButton>
        </template>
    </PageHeader>

    <AppCard>
        <DataTable :columns="columns" :rows="users" :row-key="(u) => u.id">
            <template #cell-name="{ row }">
                <span class="font-medium text-slate-800">{{ row.name }}</span>
                <span v-if="row.id === page.props.auth.user?.id" class="ms-2 text-xs text-slate-500">(أنت)</span>
            </template>
            <template #cell-username="{ row }"><span class="ltr-num">{{ row.username }}</span></template>
            <template #cell-role="{ row }">{{ roleLabels[row.role] }}</template>
            <template #cell-status="{ row }">
                <span
                    class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset"
                    :class="
                        row.is_active
                            ? 'bg-emerald-50 text-emerald-800 ring-emerald-200'
                            : 'bg-slate-100 text-slate-600 ring-slate-200'
                    "
                >
                    {{ row.is_active ? 'نشط' : 'موقوف' }}
                </span>
            </template>
            <template #cell-last_login="{ row }">
                <template v-if="row.last_login_at">{{ formatDateTime(row.last_login_at) }}</template>
                <span v-else class="text-slate-400">لم يدخل بعد</span>
            </template>
            <template #cell-actions="{ row }">
                <div class="flex items-center gap-2">
                    <AppButton variant="secondary" size="sm" @click="edit(row)"
                        ><Pencil :size="14" aria-hidden="true" /> تعديل</AppButton
                    >
                    <AppButton variant="secondary" size="sm" @click="resetPassword(row)">
                        <KeyRound :size="14" aria-hidden="true" /> كلمة المرور
                    </AppButton>
                </div>
            </template>
        </DataTable>
    </AppCard>

    <ConfirmDialog
        v-model:open="adding"
        title="إضافة موظف"
        confirm-label="إضافة"
        :processing="newUser.processing"
        @confirm="addUser"
    >
        <div class="space-y-4">
            <FormField label="الاسم" for="new-name" required :error="newUser.errors.name">
                <input id="new-name" v-model="newUser.name" :class="inputClass" />
            </FormField>
            <FormField
                label="اسم المستخدم"
                for="new-username"
                required
                :error="newUser.errors.username"
                hint="بالإنجليزية، يُستخدم لتسجيل الدخول"
            >
                <input
                    id="new-username"
                    v-model="newUser.username"
                    dir="ltr"
                    autocomplete="off"
                    :class="[inputClass, 'text-end']"
                />
            </FormField>
            <FormField label="الدور" for="new-role" required :error="newUser.errors.role">
                <select id="new-role" v-model="newUser.role" :class="inputClass">
                    <option v-for="(label, value) in roleLabels" :key="value" :value="value">{{ label }}</option>
                </select>
            </FormField>
            <FormField
                label="كلمة المرور"
                for="new-password"
                required
                :error="newUser.errors.password"
                hint="ثمانية أحرف على الأقل"
            >
                <input
                    id="new-password"
                    v-model="newUser.password"
                    type="password"
                    dir="ltr"
                    autocomplete="new-password"
                    :class="[inputClass, 'text-end']"
                />
            </FormField>
        </div>
    </ConfirmDialog>

    <ConfirmDialog
        v-model:open="editOpen"
        :title="`تعديل ${editing?.name ?? ''}`"
        confirm-label="حفظ"
        :processing="editForm.processing"
        @confirm="saveEdit"
    >
        <div class="space-y-4">
            <FormField label="الاسم" for="edit-name" required :error="editForm.errors.name">
                <input id="edit-name" v-model="editForm.name" :class="inputClass" />
            </FormField>
            <FormField label="الدور" for="edit-role" required :error="editForm.errors.role">
                <select id="edit-role" v-model="editForm.role" :class="inputClass">
                    <option v-for="(label, value) in roleLabels" :key="value" :value="value">{{ label }}</option>
                </select>
            </FormField>
            <label class="flex items-center gap-2 text-sm text-slate-700">
                <input v-model="editForm.is_active" type="checkbox" class="size-4 rounded border-line" />
                الحساب نشط
            </label>
            <p class="text-xs text-slate-500">
                إيقاف الحساب يُخرج الموظف من النظام فوراً ويمنعه من الدخول، مع بقاء سجل أعماله.
            </p>
        </div>
    </ConfirmDialog>

    <ConfirmDialog
        v-model:open="resetOpen"
        :title="`كلمة مرور جديدة لـ ${resetting?.name ?? ''}`"
        confirm-label="تعيين كلمة المرور"
        :processing="resetForm.processing"
        @confirm="saveReset"
    >
        <div class="space-y-3">
            <FormField label="كلمة المرور الجديدة" for="reset-password" required :error="resetForm.errors.password">
                <input
                    id="reset-password"
                    v-model="resetForm.password"
                    type="password"
                    dir="ltr"
                    autocomplete="new-password"
                    :class="[inputClass, 'text-end']"
                />
            </FormField>
            <p class="text-xs text-slate-500">سيُطلب من الموظف الدخول من جديد بكلمة المرور هذه على كل أجهزته.</p>
        </div>
    </ConfirmDialog>
</template>
