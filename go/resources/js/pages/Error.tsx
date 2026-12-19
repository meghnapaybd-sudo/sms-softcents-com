import { Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

// Error page in the same look as the rest of the panel (light
// background, white card, TEXTSMS logo pill, blue primary) instead of
// the framework's plain white default.
export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-[#ecf1f9] px-4 py-10 font-[Roboto,Inter,sans-serif]">
            <main className="w-full max-w-md rounded-2xl bg-white p-6 text-center shadow-lg sm:p-8">
                <div className="mb-6 flex justify-center">
                    <div className="flex items-center gap-2 rounded-full bg-slate-100 px-4 py-2">
                        <span className="flex h-9 w-10 items-center justify-center rounded-lg rounded-bl-sm bg-[#0095f6] text-xs font-extrabold text-white">
                            SMS
                        </span>
                        <span className="text-xl font-extrabold tracking-wide text-slate-900">TEXTSMS</span>
                    </div>
                </div>
                <p className="text-5xl font-extrabold text-[#4876FF]">{error.status}</p>
                <p className="mt-2 break-words text-slate-600">{error.message}</p>
                <div className="mt-6 flex flex-wrap justify-center gap-3">
                    <Link
                        href="/"
                        className="inline-flex min-h-11 items-center justify-center rounded bg-[#4876FF] px-4 py-2.5 text-sm font-medium text-white hover:bg-[#3560e0]"
                    >
                        Back to Home
                    </Link>
                    <Link
                        href="/login"
                        className="inline-flex min-h-11 items-center justify-center rounded border border-slate-300 bg-white px-4 py-2.5 text-sm font-medium text-slate-800 hover:border-[#4876FF] hover:text-[#4876FF]"
                    >
                        Login
                    </Link>
                </div>
                <p className="mt-6 text-sm text-slate-500">
                    Developed by <span className="font-semibold text-[#4876FF]">Softcents SMS</span>
                </p>
            </main>
        </div>
    );
}
