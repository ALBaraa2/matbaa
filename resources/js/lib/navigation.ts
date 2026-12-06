import { BarChart3, ClipboardList, FilePlus2, LayoutDashboard, Printer, Truck, UsersRound } from 'lucide-vue-next';
import type { Component } from 'vue';
import type { Role } from '@/types';

export interface NavItem {
    href: string;
    label: string;
    icon: Component;
}

const allOrders: NavItem = { href: '/orders', label: 'جميع الطلبات', icon: ClipboardList };

export const navByRole: Record<Role, NavItem[]> = {
    receptionist: [
        { href: '/reception', label: 'لوحة الاستقبال', icon: LayoutDashboard },
        { href: '/orders/create', label: 'طلب جديد', icon: FilePlus2 },
        allOrders,
    ],
    operator: [{ href: '/printing', label: 'لوحة التنفيذ', icon: Printer }, allOrders],
    delivery: [{ href: '/delivery', label: 'لوحة التسليم', icon: Truck }, allOrders],
    admin: [
        { href: '/admin', label: 'لوحة الإدارة', icon: LayoutDashboard },
        allOrders,
        { href: '/reports', label: 'التقارير', icon: BarChart3 },
        { href: '/users', label: 'المستخدمون', icon: UsersRound },
    ],
};

/** The item for the current page: the longest href that the URL starts with, so /orders/create doesn't also light up /orders. */
export function activeHref(items: NavItem[], url: string) {
    const path = url.split('?')[0];
    return items
        .filter((item) => path === item.href || path.startsWith(item.href + '/'))
        .sort((a, b) => b.href.length - a.href.length)[0]?.href;
}
