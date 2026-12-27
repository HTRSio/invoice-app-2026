const money = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export function formatMoney(amount: string): string {
    return `£ ${money.format(Number(amount))}`;
}

// Intl shortens September to "Sept" in British English, but the design writes "20 Sep 2021".
export function formatDate(date: string): string {
    return new Date(date).toUTCString().slice(5, 16);
}
