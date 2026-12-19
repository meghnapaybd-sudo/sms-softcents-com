import { Form, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, Rates, SenderId } from '../types';
import { taka } from '../types';

interface Props {
    senders: Paginator<SenderId>;
    rates: Rates;
    balance_paisa: number;
}

// Mirrors the server segment rules for a live estimate; the server re-counts.
function analyze(body: string): { encoding: string; units: number; segments: number } {
    if (!body) return { encoding: 'gsm7', units: 0, segments: 0 };
    const gsm7 = /^[@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#$¤%&'()*+,\-./0-9:;<=>?¡A-ZÄÖÑÜ§¿a-zäöñüà\f^{}\\[~]|€]*$/;
    if (gsm7.test(body)) {
        const units = [...body].reduce((n, ch) => n + ('\f^{}\\[~]|€'.includes(ch) ? 2 : 1), 0);
        return { encoding: 'gsm7', units, segments: units <= 160 ? 1 : Math.ceil(units / 153) };
    }
    const units = [...body].reduce((n, ch) => n + (ch.codePointAt(0)! > 0xffff ? 2 : 1), 0);
    return { encoding: 'ucs2', units, segments: units <= 70 ? 1 : Math.ceil(units / 67) };
}

export default function SendSms({ senders, rates, balance_paisa }: Props) {
    const [body, setBody] = useState('');
    const [recipients, setRecipients] = useState('');
    const [senderId, setSenderId] = useState('');

    const estimate = useMemo(() => {
        const a = analyze(body);
        const count = recipients.split(/[\s,;]+/).filter(Boolean).length;
        const sender = senders.data.find((s) => String(s.id) === senderId);
        const rate = sender?.masking ? rates.masking_paisa : rates.non_masking_paisa;
        return { ...a, count, cost: a.segments * count * rate };
    }, [body, recipients, senderId, senders.data, rates]);

    return (
        <Layout title="Send SMS">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <p className="mb-4 text-sm text-slate-600">Current Balance: <strong>{taka(balance_paisa)}</strong></p>
                <Form action="/send" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Sender ID (select an approved Sender ID for masking)
                                <select
                                    name="sender_id"
                                    value={senderId}
                                    onChange={(e) => setSenderId(e.target.value)}
                                    className={inputClass}
                                >
                                    <option value="">Non-Masking ({taka(rates.non_masking_paisa)}/segment)</option>
                                    {senders.data.map((s) => (
                                        <option key={s.id} value={s.id}>
                                            {s.name} {s.masking ? `(masking, ${taka(rates.masking_paisa)}/segment)` : '(non-masking)'}
                                        </option>
                                    ))}
                                </select>
                                {errors.sender_id && <span className="text-red-600">{errors.sender_id}</span>}
                            </label>
                            <label className="block text-sm">
                                Numbers (separate by comma or new line)
                                <textarea
                                    name="recipients"
                                    required
                                    rows={4}
                                    value={recipients}
                                    onChange={(e) => setRecipients(e.target.value)}
                                    placeholder={'01712345678\n01912345678'}
                                    className={inputClass}
                                />
                                {errors.recipients && <span className="text-red-600">{errors.recipients}</span>}
                            </label>
                            <label className="block text-sm">
                                Message
                                <textarea
                                    name="body"
                                    required
                                    rows={5}
                                    value={body}
                                    onChange={(e) => setBody(e.target.value)}
                                    placeholder="Write your message..."
                                    className={inputClass}
                                />
                                {errors.body && <span className="text-red-600">{errors.body}</span>}
                            </label>
                            <p className="rounded bg-slate-50 px-3 py-2 text-sm text-slate-700">
                                {estimate.encoding === 'ucs2' ? 'Unicode' : 'English'} · {estimate.units} characters ·{' '}
                                {estimate.segments} segment · {estimate.count} recipients · Estimated cost {taka(estimate.cost)}
                            </p>
                            <div className="flex flex-wrap gap-3">
                                <Link href="/messages" className="rounded-md border border-slate-300 px-4 py-2 text-sm text-slate-700 hover:bg-slate-50">Cancel</Link>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Send SMS
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
