import { accountStatusLabels, paymentMethodLabels } from '@/lib/labels';
import type { AccountStatus, PaymentMethod, Role } from '@/types';

/** Account details belong to delivery and administration. The server enforces this; the UI only hides empty columns. */
export const canViewAccount = (role?: Role) => role === 'delivery' || role === 'admin';

export function describeAccount(status: AccountStatus, method?: PaymentMethod | null) {
    return method ? `${accountStatusLabels[status]} — ${paymentMethodLabels[method]}` : accountStatusLabels[status];
}
