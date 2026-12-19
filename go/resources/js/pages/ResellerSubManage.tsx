import { Link } from '@inertiajs/react';
import Layout, { cardClass } from '../components/Layout';
import { BalanceLine, ChildManageTable, PageHead, greenButtonClass } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { Paginator, User } from '../types';

export default function ResellerSubManage(props: ResellerPageProps & {
    children: Paginator<User>; search?: string;
}) {
    return (
        <Layout title="Manage Sub Resellers">
            <div className={cardClass}>
            <PageHead icon="sitemap" title="Sub Resellers">
                <Link href="/reseller/sub-resellers/create" className={greenButtonClass}>+ Add New SSP</Link>
            </PageHead>
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <ChildManageTable children={props.children} search={props.search}
                action="/reseller/sub-resellers" emptyText="No sub-resellers found."
                actorId={props.actor_id} />
            </div>
        </Layout>
    );
}
