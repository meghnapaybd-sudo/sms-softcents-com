import { useEffect, useState } from 'react';
import Layout from '../components/Layout';
import { DashboardContent } from './Dashboard';
import type { DashboardData } from './Dashboard';

/*
 * Admin landing (/admin) = old PHP admin dashboard exactly: filter bar,
 * 10 stat cards, gateway live balances, two charts, New Registered
 * Customers. Data comes from /admin/dashboard/data (real DB figures).
 * Sender ID approvals live on Manage Senderids, users on Manage
 * Customers — no extra sections here, like the old panel.
 */
export default function Admin() {
    const [dashboard, setDashboard] = useState<DashboardData | null>(null);
    const [failed, setFailed] = useState(false);

    useEffect(() => {
        let alive = true;
        fetch('/admin/dashboard/data?filter=today', { headers: { Accept: 'application/json' } })
            .then((res) => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`);
                return res.json() as Promise<DashboardData>;
            })
            .then((data) => {
                if (alive) setDashboard(data);
            })
            .catch(() => {
                if (alive) setFailed(true);
            });
        return () => {
            alive = false;
        };
    }, []);

    return (
        <Layout title="Dashboard" hideTitle>
            {dashboard ? (
                <DashboardContent initial={dashboard} />
            ) : (
                <div className="mb-8 rounded-xl bg-white p-6 text-sm text-slate-500 shadow-sm">
                    {failed ? 'Could not load dashboard data. Please refresh the page.' : 'Loading dashboard…'}
                </div>
            )}
        </Layout>
    );
}
