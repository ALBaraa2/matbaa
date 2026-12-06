// Field names and values match the JSON the Go models send (models/user.go, models/order.go).

export type Role = 'receptionist' | 'operator' | 'delivery' | 'admin';
export type OrderStatus =
    | 'pending'
    | 'in_progress'
    | 'external_waiting'
    | 'external_arrived'
    | 'ready'
    | 'delivered'
    | 'cancelled';
export type AccountStatus = 'paid' | 'on_account';
export type PaymentMethod = 'bank' | 'palpay' | 'jawwal' | 'cash';
export type PrintType = 'bw' | 'color' | 'binding' | 'other';
export type OrderPriority = 'normal' | 'urgent';
export type PrintLocation = 'internal' | 'external';
export type EventType =
    | 'created'
    | 'started'
    | 'completed'
    | 'received_for_delivery'
    | 'external_arrived'
    | 'external_received'
    | 'external_ready'
    | 'delivered'
    | 'account_recorded'
    | 'account_settled'
    | 'cancelled';

/** The logged-in user, shared with every page as `auth.user`. */
export interface AuthUser {
    id: number;
    name: string;
    username: string;
    role: Role;
}

export interface StaffMember {
    id: number;
    name: string;
}

export interface Customer {
    id: number;
    name: string;
    phone: string;
}

export interface Attachment {
    id: number;
    original_name: string;
    mime: string;
    size: number;
}

export interface OrderEvent {
    id: number;
    type: EventType;
    at: string;
    user?: StaffMember;
    order?: Order;
    details: { account_status?: AccountStatus; payment_method?: PaymentMethod } | null;
}

export interface Order {
    id: number;
    number: string;
    description: string;
    priority: OrderPriority;
    print_location: PrintLocation;
    print_type: PrintType;
    paper_type: string;
    pages: number;
    copies: number;
    specs: string;
    notes: string;
    status: OrderStatus;
    created_by: number;
    operator_id: number | null;
    received_for_delivery_by: number | null;
    created_at: string;
    started_at: string | null;
    completed_at: string | null;
    external_arrived_at: string | null;
    received_for_delivery_at: string | null;
    delivered_at: string | null;
    cancelled_at: string | null;
    /** Left out by the server for roles that may not see account details. */
    account_status?: AccountStatus | null;
    payment_method?: PaymentMethod | null;
    settled_at?: string | null;
    settlement_method?: PaymentMethod | null;

    customer?: Customer;
    creator?: StaffMember;
    operator?: StaffMember;
    receiver?: StaffMember;
    deliverer?: StaffMember;
    events?: OrderEvent[];
    attachment?: Attachment;
}

export interface Durations {
    to_printing: number | null;
    printing: number | null;
    to_delivery_clerk: number | null;
    to_external_receipt: number | null;
    to_customer: number | null;
    total: number | null;
}

export interface PageLink {
    url?: string;
    label: string;
    page?: number;
    active?: boolean;
}

/** The paginator JSON the Go backend sends (pagination.Paginator). */
export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    from: number | null;
    to: number | null;
    total: number;
    links: PageLink[];
    prev_page_url: string | null;
    next_page_url: string | null;
}

/** Order counts for the dashboards (actions.Overview). */
export interface Overview {
    total: number;
    today: number;
    pending: number;
    in_progress: number;
    external_waiting: number;
    external_arrived: number;
    ready: number;
    delivered: number;
    delivered_today: number;
    cancelled: number;
    paid: number;
    on_account: number;
}

export interface StaffCount {
    id: number;
    name: string;
    count: number;
    average_ms: number | null;
}

/** Print times and work per employee (actions.Performance). */
export interface Performance {
    average_ms: number | null;
    threshold_ms: number | null;
    slow: { number: string; printing_ms: number }[];
    operators: StaffCount[];
    clerks: StaffCount[];
}
