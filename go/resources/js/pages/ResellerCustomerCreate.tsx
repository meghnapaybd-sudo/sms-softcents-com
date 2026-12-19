import Layout from '../components/Layout';
import { BalanceLine, ChildCreateForm } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';

export default function ResellerCustomerCreate(props: ResellerPageProps) {
    return (
        <Layout title="Create Customer">
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <ChildCreateForm childRole="customer" label="Create Customer"
                masking={props.masking_rate_paisa} nonMasking={props.non_masking_rate_paisa}
                manageHref="/reseller/customers" />
        </Layout>
    );
}
