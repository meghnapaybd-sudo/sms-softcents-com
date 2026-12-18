export interface User {
    id: number;
    name: string;
    email: string;
    phone?: string | null;
    role: 'admin' | 'customer';
    balance_paisa: number;
    parent_id?: number | null;
    masking_rate_paisa?: number;
    non_masking_rate_paisa?: number;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

export interface Rates {
    masking_paisa: number;
    non_masking_paisa: number;
}

export interface SmsPackage {
    id: number;
    name: string;
    price_paisa: number;
    balance_credit_paisa: number;
    masking_rate_paisa: number;
    non_masking_rate_paisa: number;
    validity_days: number;
    active: boolean;
}

export interface SenderId {
    id: number;
    user_id: number;
    name: string;
    masking: boolean;
    status: string;
    created_at: string;
    user?: User;
}

export interface Campaign {
    id: number;
    sender_label: string;
    masking: boolean;
    body: string;
    encoding: string;
    segments: number;
    recipient_count: number;
    total_cost_paisa: number;
    status: string;
    source: string;
    created_at: string;
}

export interface SmsMessage {
    id: number;
    campaign_id: number;
    recipient: string;
    body: string;
    encoding: string;
    segments: number;
    cost_paisa: number;
    status: string;
    provider_id?: string | null;
    dlr_status?: string | null;
    created_at: string;
}

export interface Transaction {
    id: number;
    type: string;
    amount_paisa: number;
    balance_after_paisa: number;
    reference?: string | null;
    created_at: string;
}

export interface Contact {
    id: number;
    name: string;
    phone: string;
    groups?: ContactGroup[];
}

export interface ContactGroup {
    id: number;
    name: string;
    contacts_count?: number;
}

export interface SmsTemplate {
    id: number;
    name: string;
    text: string;
    status: boolean;
    created_at: string;
}

export interface ApiKey {
    id: number;
    name: string;
    prefix: string;
    last_used_at?: string | null;
    revoked_at?: string | null;
    created_at: string;
}

export function taka(paisa: number): string {
    return `৳${(paisa / 100).toFixed(2)}`;
}

export interface SenderIp {
    id: number;
    ip_address: string;
    status: boolean;
    note?: string;
    created_at: string;
}

export interface InboxMessage {
    id: number;
    sender: string;
    receiver: string;
    message: string;
    is_read: boolean;
    received_at?: string | null;
    created_at: string;
}

export interface SupportTicket {
    id: number;
    ticket_no: string;
    department: string;
    subject: string;
    message: string;
    priority: string;
    status: string;
    created_at: string;
    user?: User;
}

export interface SupportTicketReply {
    id: number;
    sender_type: string;
    sender_name?: string | null;
    message: string;
    created_at: string;
}

export interface Plan {
    id: number; title: string; price_paisa: number;
    masking_rate_paisa: number; non_masking_rate_paisa: number;
    total_sms: number; duration: string; status: boolean;
}
export interface Recharge {
    id: number; amount_paisa: number; invoice_no: string; status: string; created_at: string; user?: User;
}
export interface PlanSubscribe {
    id: number; price_paisa: number; status: string; created_at: string; plan?: Plan; user?: User;
}

export interface CmsItem {
    id: number;
    type: string;
    slug: string;
    title: string;
    excerpt?: string | null;
    body?: string | null;
    image_url?: string | null;
    status: boolean;
    created_at?: string;
}

export interface Gateway {
    id: number;
    user_id?: number | null;
    name: string;
    driver: string;
    mode: string;
    status: boolean;
    is_manual: boolean;
    charge_paisa: number;
    currency: string;
}
