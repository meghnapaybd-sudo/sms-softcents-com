import Layout, { Pagination } from '../components/Layout';
import type { Paginator, Rates, SmsPackage } from '../types';
import { taka } from '../types';
import { PackageGrid } from './Home';

interface Props {
    packages: Paginator<SmsPackage>;
    rates: Rates;
}

export default function Pricing({ packages, rates }: Props) {
    return (
        <Layout title="Pricing — প্যাকেজ ও রেট">
            <p className="mb-6 text-slate-700">
                Default রেট: non-masking {taka(rates.non_masking_paisa)}/segment, masking {taka(rates.masking_paisa)}/segment।
                English SMS-এ 160 অক্ষরে 1 segment, বাংলা (Unicode) SMS-এ 70 অক্ষরে 1 segment।
            </p>
            <PackageGrid packages={packages.data} />
            <Pagination prev={packages.prev_page_url} next={packages.next_page_url} />
        </Layout>
    );
}
