<script setup lang="ts" generic="T">
export interface Column {
    key: string;
    header: string;
    class?: string;
}

withDefaults(
    defineProps<{
        columns: Column[];
        rows: T[];
        rowKey: (row: T) => string | number;
        empty?: string;
    }>(),
    { empty: 'لا توجد بيانات لعرضها' },
);

defineSlots<Record<`cell-${string}`, (props: { row: T }) => unknown>>();
</script>

<template>
    <p v-if="rows.length === 0" class="px-5 py-10 text-center text-sm text-slate-500">{{ empty }}</p>
    <div v-else class="overflow-x-auto print:overflow-visible">
        <table class="w-full border-collapse text-sm">
            <thead>
                <tr class="border-b border-line bg-slate-50/70 text-[13px] text-slate-500">
                    <th
                        v-for="col in columns"
                        :key="col.key"
                        scope="col"
                        class="px-3.5 py-2.5 text-start font-medium whitespace-nowrap first:ps-5 last:pe-5"
                        :class="col.class"
                    >
                        {{ col.header }}
                    </th>
                </tr>
            </thead>
            <tbody>
                <tr
                    v-for="row in rows"
                    :key="rowKey(row)"
                    class="border-b border-line last:border-0 hover:bg-slate-50/60"
                >
                    <td
                        v-for="col in columns"
                        :key="col.key"
                        class="px-3.5 py-3 align-middle first:ps-5 last:pe-5"
                        :class="col.class"
                    >
                        <slot :name="`cell-${col.key}`" :row="row">{{
                            (row as Record<string, unknown>)[col.key]
                        }}</slot>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>
