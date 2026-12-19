import { Form, Link, usePage } from '@inertiajs/react';
import { buttonClass, cardClass, inputClass } from './Layout';

// Old PHP panel "Api Key & Secret" page (users/client-secret/index):
// card, "Your client secret" heading, Documentation button top-right,
// "Your Client Secret" input with Re-Generate beside it. The secret is
// hashed at rest, so it is shown in the input right after regenerating;
// otherwise the old placeholder text is shown.
export default function ClientSecretCard({ client_id, has_secret }: { client_id: string; has_secret: boolean }) {
    const flash = (usePage().props as { flash?: Record<string, string> }).flash;
    const secret = flash?.client_secret ?? '';
    const origin = typeof window !== 'undefined' ? window.location.origin : '';
    const shownSecret = secret || 'YOUR_CLIENT_SECRET';
    const sendUrl = `${origin}/api/v1/send-sms?clientId=${client_id || 'YOUR_CLIENT_ID'}&clientSecret=${shownSecret}&senderId=SENDER_ID&numbers=8801700000000&message=Hello+World`;
    const balanceUrl = `${origin}/api/v1/check-balance?clientId=${client_id || 'YOUR_CLIENT_ID'}&clientSecret=${shownSecret}`;

    return (
        <>
            <div className={`${cardClass} mb-6`}>
                <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                    <h4 className="text-lg font-semibold">Your client secret</h4>
                    <Link href="/docs" className="inline-flex items-center gap-1 rounded bg-[#4876FF] px-3 py-1.5 text-sm text-white hover:bg-[#3560d8]">
                        <svg aria-hidden viewBox="0 0 24 24" className="h-4 w-4 fill-current"><path d="M18 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V4a2 2 0 0 0-2-2ZM6 4h5v8l-2.5-1.5L6 12V4Z" /></svg> Documention
                    </Link>
                </div>
                <div className="mb-4 grid gap-3 sm:grid-cols-[2fr_1fr] sm:items-end">
                    <div>
                        <label className="mb-1 block text-sm">Your Client ID</label>
                        <input type="text" readOnly value={client_id} placeholder="Generate api key here" className={`${inputClass} font-mono`} />
                    </div>
                    <button
                        type="button"
                        className="rounded border border-slate-300 px-3 py-2 text-sm hover:bg-slate-50"
                        onClick={() => client_id && navigator.clipboard?.writeText(client_id)}
                    >
                        Copy Client ID
                    </button>
                </div>
                <Form action="/users/developer-options/regenerate-secret" method="post">
                    {({ processing }) => (
                        <div className="grid gap-3 sm:grid-cols-[2fr_1fr] sm:items-end">
                            <div>
                                <label className="mb-1 block text-sm">Your Client Secret</label>
                                <input
                                    type="text"
                                    name="client_secret"
                                    readOnly
                                    value={secret}
                                    placeholder={has_secret ? '••••••••••••••••••••••••••••••••' : 'Generate api key here'}
                                    className={`${inputClass} font-mono`}
                                />
                            </div>
                            <button type="submit" disabled={processing} className={`${buttonClass} px-4 py-2.5`}>
                                Re-Generate
                            </button>
                        </div>
                    )}
                </Form>
                {secret && <p className="mt-3 text-sm text-amber-700">Copy your new client secret now — for security it will not be shown again.</p>}
                {!secret && has_secret && <p className="mt-3 text-sm text-slate-500">Your client secret is set. Re-Generate to create a new one (the old secret will stop working).</p>}
            </div>

            <div className={`${cardClass} mb-6 space-y-4 text-sm`}>
                <h4 className="text-base font-semibold">API Sample</h4>
                <div>
                    <p className="mb-1 font-medium">Send SMS (GET)</p>
                    <code className="block break-all rounded bg-slate-50 p-3 font-mono text-xs">{sendUrl}</code>
                </div>
                <div>
                    <p className="mb-1 font-medium">Check Balance (GET)</p>
                    <code className="block break-all rounded bg-slate-50 p-3 font-mono text-xs">{balanceUrl}</code>
                </div>
                <div>
                    <p className="mb-1 font-medium">Send SMS (POST JSON)</p>
                    <code className="block whitespace-pre-wrap break-all rounded bg-slate-50 p-3 font-mono text-xs">{`curl -X POST "${origin}/api/v1/send-sms" -H "Content-Type: application/json" -d '{"clientId":"${client_id || 'YOUR_CLIENT_ID'}","clientSecret":"${shownSecret}","senderId":"SENDER_ID","numbers":"8801700000000","message":"Hello World"}'`}</code>
                </div>
            </div>
        </>
    );
}
