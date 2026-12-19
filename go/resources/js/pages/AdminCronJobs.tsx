import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

interface Job {
    name: string;
    title?: string;
    schedule: string;
    command?: string;
    description: string;
}

export default function AdminCronJobs({ jobs }: { jobs: Job[] }) {
    return (
        <Layout title="Cron Jobs Settings">
            <p className="mb-4 text-sm text-slate-600">
                Scheduled commands run in separate systemd units; this page only lists them.
            </p>
            <div className="space-y-4">
                {jobs.map((j) => (
                    <div key={j.name} className={cardClass}>
                        <h2 className="mb-3 font-semibold">{j.title ?? j.name}</h2>
                        <div className="flex flex-wrap gap-2">
                            <input readOnly value={j.command ?? j.name} className={`${inputClass} min-w-56 flex-1 font-mono text-xs sm:w-auto`} />
                            <button
                                type="button"
                                className={buttonClass}
                                onClick={() => navigator.clipboard?.writeText(j.command ?? j.name)}
                            >
                                Copy
                            </button>
                        </div>
                        <p className="mt-2 text-sm text-slate-600">{j.description}</p>
                        <p className="mt-1 text-xs text-slate-400">
                            {j.name} · {j.schedule}
                        </p>
                    </div>
                ))}
            </div>
        </Layout>
    );
}
