export type InvoiceStatus = 'draft' | 'pending' | 'paid';

export interface Address {
    street: string;
    city: string;
    post_code: string;
    country: string;
}

export interface InvoiceItem {
    id: number;
    name: string;
    quantity: number;
    price: string;
    total: string;
}

export interface InvoiceSummary {
    number: string;
    status: InvoiceStatus;
    due_on: string | null;
    client_name: string;
    total: string;
}

export interface Invoice extends InvoiceSummary {
    description: string;
    issued_on: string | null;
    payment_terms: number;
    client_email: string;
    sender_address: Address;
    client_address: Address;
    items: InvoiceItem[];
}

export interface InvoiceInput {
    description: string;
    issued_on: string;
    payment_terms: number;
    client_name: string;
    client_email: string;
    sender_address: Address;
    client_address: Address;
    items: InvoiceItemInput[];
}

export interface InvoiceItemInput {
    name: string;
    quantity: number | string;
    price: number | string;
}
