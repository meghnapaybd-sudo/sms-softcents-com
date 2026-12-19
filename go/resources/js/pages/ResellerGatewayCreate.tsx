import Layout, { cardClass } from '../components/Layout';
import { BalanceLine, PageHead } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import { GatewayForm } from '../components/ResellerGatewayForm';

export default function ResellerGatewayCreate(props: ResellerPageProps & { drivers: string[] }) {
    return (
        <Layout title="Add Gateway">
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <div className={`${cardClass} max-w-xl`}>
                <PageHead icon="card" title="Add Payment Gateway" />
                <p className="mb-3 text-sm text-slate-600">
                    Your downline will see this gateway when recharging. Never enter a secret/API key here —
                    only the config reference (env/vault name).
                </p>
                <GatewayForm action="/reseller/gateways" method="post" drivers={props.drivers} submitLabel="Add Gateway" />
            </div>
        </Layout>
    );
}
