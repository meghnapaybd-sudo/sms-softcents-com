import Layout from '../components/Layout';
import { BalanceLine, ChildCreateForm } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';

export default function ResellerSubCreate(props: ResellerPageProps) {
    return (
        <Layout title="Create Sub Reseller">
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <ChildCreateForm childRole="ssp" label="Create Sub Reseller"
                masking={props.masking_rate_paisa} nonMasking={props.non_masking_rate_paisa}
                manageHref="/reseller/sub-resellers" />
        </Layout>
    );
}
