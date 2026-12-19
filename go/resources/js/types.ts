export interface User {
    id: number;
    name: string;
    email: string;
    phone?: string | null;
    role: 'superadmin' | 'admin' | 'sp' | 'ssp' | 'customer';
    username?: string | null;
    status?: string;
    balance_paisa: number;
    parent_id?: number | null;
    masking_rate_paisa?: number;
    non_masking_rate_paisa?: number;
    image?: string | null;
    company_name?: string | null;
    white_label_title?: string | null;
    address?: string | null;
    low_blnc_alrt_paisa?: number;
    created_at?: string;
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

/** Display currency (server-converted; stored amounts stay BDT paisa). */
export interface CurrencyInfo {
    code: string;
    name: string;
    symbol: string;
    position: 'left' | 'right';
    rate: number;
    is_default: boolean;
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
    gateway_id?: number | null;
    name: string;
    masking: boolean;
    is_default?: boolean;
    status: string;
    created_at: string;
    user?: User;
}

export interface Campaign {
    id: number;
    name?: string | null;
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
    user?: User;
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
    gateway_id?: number | null;
    gateway_name?: string | null;
    gateway_driver?: string | null;
    gateway_txnid?: string | null;
    mno_txnid?: string | null;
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
    email?: string | null;
    status?: boolean;
    created_at?: string;
    groups?: ContactGroup[];
}

export interface ContactGroup {
    id: number;
    name: string;
    status?: boolean;
    created_at?: string;
    contacts_count?: number;
}

/** PHP recipient-list campaign (campaign_groups): a named numbers list. */
export interface CampaignList {
    id: number;
    name: string;
    numbers: string;
    total_numbers: number;
    description?: string | null;
    status: boolean;
    created_at: string;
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
    user_id?: number;
    ip_address: string;
    status: boolean;
    note?: string;
    browser?: string | null;
    created_at: string;
    user?: User;
}

export interface InboxMessage {
    id: number;
    user_id?: number | null;
    gateway_type?: string | null;
    user?: User | null;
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
    last_reply_at?: string | null;
    created_at: string;
    updated_at?: string;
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
    allow_api?: boolean; features?: string | null;
    masking_rate_paisa: number; non_masking_rate_paisa: number;
    total_sms: number; duration: string; status: boolean;
}
export interface Recharge {
    id: number; amount_paisa: number; invoice_no: string; status: string; created_at: string; user?: User;
    gateway_id?: number | null;
    payment_method?: string | null; transaction_id?: string | null; proof_image?: string | null;
    notes?: string | null; manual_data?: string | null;
}
export interface PlanSubscribe {
    id: number; price_paisa: number; status: string; created_at: string; plan?: Plan; user?: User;
    invoice_no?: string | null; total_sms?: number; will_expire?: string | null;
    gateway_id?: number | null;
    payment_method?: string | null; transaction_id?: string | null;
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
    charge_percent_x100?: number;
    currency: string;
    instructions?: string | null;
}

export interface QueueStats {
    pending: number;
    delayed: number;
    reserved: number;
    failed: number;
    by_queue: { queue: string; total: number }[];
    queued_messages: number;
    gateway_name: string;
}

export interface SmsGateway {
    id: number;
    name: string;
    type_id?: number | null;
    driver: string;
    namespace?: string | null;
    priority: number;
    status: boolean;
    masking_rate_paisa: number;
    non_masking_rate_paisa: number;
    last_balance_paisa?: number | null;
    last_balance_status?: string | null;
    last_balance_at?: string | null;
    params_sanitized?: string;
    sender_count?: number;
    created_at: string;
}

export interface GatewayType {
    id: number;
    name: string;
    inputs: string;
    namespace?: string | null;
    driver?: string | null;
    status: boolean;
    created_at: string;
}

export interface Currency {
    id: number;
    name: string;
    code: string;
    rate: number;
    symbol?: string | null;
    position?: string | null;
    status: boolean;
    is_default: boolean;
    created_at: string;
}

export interface BlogComment {
    id: number;
    blog_id: number;
    comment_id?: number | null;
    name: string;
    email: string;
    comment: string;
    status: boolean;
    created_at: string;
    blog?: CmsItem;
}

export interface NewsletterSubscriber {
    id: number;
    email: string;
    status: string;
    created_at: string;
}
