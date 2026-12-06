import type {
    AccountStatus,
    EventType,
    OrderPriority,
    OrderStatus,
    PaymentMethod,
    PrintLocation,
    PrintType,
    Role,
} from '@/types';

export const roleLabels: Record<Role, string> = {
    receptionist: 'موظف الاستقبال',
    operator: 'موظف التنفيذ',
    delivery: 'موظف التسليم والتحصيل',
    admin: 'مدير النظام',
};

export const roleHome: Record<Role, string> = {
    receptionist: '/reception',
    operator: '/printing',
    delivery: '/delivery',
    admin: '/admin',
};

export const statusLabels: Record<OrderStatus, string> = {
    pending: 'بانتظار التنفيذ',
    in_progress: 'قيد التنفيذ',
    external_waiting: 'بانتظار وصول المطبوعات',
    external_arrived: 'وصلت المطبوعات',
    ready: 'جاهز للتسليم',
    delivered: 'تم التسليم',
    cancelled: 'ملغي',
};

export const printLocationLabels: Record<PrintLocation, string> = {
    internal: 'طباعة داخلية',
    external: 'طباعة خارجية',
};

export const priorityLabels: Record<OrderPriority, string> = {
    normal: 'عادي',
    urgent: 'مستعجل',
};

export const accountStatusLabels: Record<AccountStatus, string> = {
    paid: 'تم الدفع',
    on_account: 'مرحّل على الحساب',
};

export const paymentMethodLabels: Record<PaymentMethod, string> = {
    bank: 'بنك',
    palpay: 'بال بي (PalPay)',
    jawwal: 'جوال باي (Jawwal Pay)',
    cash: 'كاش (Cash)',
};

export const printTypeLabels: Record<PrintType, string> = {
    bw: 'أبيض وأسود',
    color: 'ملوّن',
    binding: 'تجليد',
    other: 'أخرى',
};

export const activityLabels: Record<EventType, string> = {
    created: 'تم تسجيل الطلب',
    started: 'تم استلام الطلب وبدء التنفيذ',
    completed: 'تم إنهاء التنفيذ',
    received_for_delivery: 'تم استلام المطبوعات للتسليم',
    external_arrived: 'تم تسجيل وصول المطبوعات',
    external_received: 'تم استلام المطبوعات من الجهة الخارجية',
    external_ready: 'أصبح الطلب جاهزاً للتسليم',
    delivered: 'تم تسليم الطلب للزبون',
    account_recorded: 'تم تسجيل حالة الحساب',
    account_settled: 'تمت تسوية الحساب',
    cancelled: 'تم إلغاء الطلب',
};

/** The same stages named as steps still to come. */
export const stageNames: Partial<Record<EventType, string>> = {
    started: 'استلام الطلب وبدء التنفيذ',
    completed: 'إنهاء التنفيذ',
    received_for_delivery: 'استلام المطبوعات للتسليم',
    external_arrived: 'تسجيل وصول المطبوعات',
    external_received: 'استلام المطبوعات من الجهة الخارجية',
    external_ready: 'جاهز للتسليم',
    delivered: 'تسليم الطلب للزبون',
    account_recorded: 'تسجيل حالة الحساب',
    account_settled: 'تسوية الحساب',
};

export const paperTypes = [
    'A4 عادي 80 غم',
    'A4 سميك 100 غم',
    'A3 عادي 80 غم',
    'ورق لامع 150 غم',
    'ورق مقوّى 250 غم',
    'ورق لاصق',
    'أخرى',
];
