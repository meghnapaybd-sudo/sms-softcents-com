import { Pagination } from '../components/Layout';
import WebLayout from '../components/WebLayout';
import type { CurrencyInfo, Paginator, Rates, SmsPackage } from '../types';
import { taka } from '../types';
import { PackageGrid } from './Home';

interface Props {
    packages: Paginator<SmsPackage>;
    rates: Rates;
    currency?: CurrencyInfo;
    package_price_displays?: Record<string, string>;
    rates_display?: { masking: string; non_masking: string };
}

export default function Pricing({ packages, rates, currency, package_price_displays, rates_display }: Props) {
    return (
        <WebLayout title="Pricing">
            <p className="mb-6 max-w-3xl text-slate-700">
                Default rates: non-masking {rates_display?.non_masking ?? taka(rates.non_masking_paisa)}/segment,
                masking {rates_display?.masking ?? taka(rates.masking_paisa)}/segment
                {currency && currency.code !== 'BDT' ? ` (shown in ${currency.code})` : ''}. One English SMS
                segment is 160 characters; one Bangla (Unicode) SMS segment is 70 characters.
            </p>
            <PackageGrid packages={packages.data} priceDisplays={package_price_displays} />
            <Pagination prev={packages.prev_page_url} next={packages.next_page_url} />
        </WebLayout>
    );
}
