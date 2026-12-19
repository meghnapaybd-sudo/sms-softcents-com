import { Link } from '@inertiajs/react';
import Layout, { cardClass } from '../components/Layout';
import { BalanceLine, ChildManageTable, PageHead, greenButtonClass } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { Paginator, User } from '../types';

export default function ResellerCustomerManage(props: ResellerPageProps & {
    children: Paginator<User>; search?: string;
    scope?: string; hierarchy?: boolean; parent_names?: Record<string, string>;
}) {
    return (
        <Layout title="Manage Customers">
            <div className={cardClass}>
            <PageHead icon="users" title={props.hierarchy ? 'Downline Customers' : 'Customers List'}>
                <Link href="/reseller/customers/create" className={greenButtonClass}>
                    + {props.hierarchy ? 'Add New Direct Customer' : 'Add New Customer'}
                </Link>
            </PageHead>
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <ChildManageTable children={props.children} search={props.search}
                action="/reseller/customers" emptyText="No customers found."
                actorId={props.actor_id} hierarchy={props.hierarchy}
                scope={props.scope} parentNames={props.parent_names} />
            </div>
        </Layout>
    );
}
