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
    events?: OrderEvent[];
    attachment?: Attachment;
}
