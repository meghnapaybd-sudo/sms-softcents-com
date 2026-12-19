import { Link } from '@inertiajs/react';
import { useEffect, useMemo, useState } from 'react';
import { buttonClass, inputClass } from '../components/Layout';
import type { Paginator, Rates, SenderId, SmsTemplate } from '../types';
import { taka } from '../types';

/*
 * Shared fields for the separate Quick / Group / Bulk SMS and Create
 * Campaign pages, mirroring the legacy PHP send forms: Sender ID select,
 * schedule type + datetime, SMS Type radio (Text/Unicode), Insert SMS
 * Template modal table, message content with char/segment/cost counter,
 * Cancel + Send with the PHP confirm modal (old/new balance, cost,
 * sender, recipients, parts, rate, char info, preview). Each page keeps
 * its own form and submit target; the confirm modal's button is the
 * form's real submit.
 */

export interface SendPageProps {
    senders: Paginator<SenderId>;
    templates: Paginator<SmsTemplate>;
    rates: Rates;
    balance_paisa: number;
}

// Mirrors the server segment rules for a live estimate; the server re-counts.
export function analyze(body: string): { encoding: string; units: number; segments: number; perSms: number } {
    if (!body) return { encoding: 'gsm7', units: 0, segments: 0, perSms: 160 };
    const gsm7 = /^[@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#$¤%&'()*+,\-./0-9:;<=>?¡A-ZÄÖÑÜ§¿a-zäöñüà\f^{}\\[~]|€]*$/;
    if (gsm7.test(body)) {
        const units = [...body].reduce((n, ch) => n + ('\f^{}\\[~]|€'.includes(ch) ? 2 : 1), 0);
        return { encoding: 'gsm7', units, segments: units <= 160 ? 1 : Math.ceil(units / 153), perSms: units <= 160 ? 160 : 153 };
    }
    const units = [...body].reduce((n, ch) => n + (ch.codePointAt(0)! > 0xffff ? 2 : 1), 0);
    return { encoding: 'ucs2', units, segments: units <= 70 ? 1 : Math.ceil(units / 67), perSms: units <= 70 ? 70 : 67 };
}

export function countNumbers(text: string): number {
    return text.split(/[\s,;]+/).filter(Boolean).length;
}

/** Range-sliced recipient count, mirroring the server ApplyRange. */
export function rangedCount(total: number, start: number, end: number): number {
    let n = total;
    if (start > 1) n = Math.max(0, total - (start - 1));
    if (end > 0) {
        const keep = start > 1 ? end - start + 1 : end;
        n = Math.min(n, Math.max(0, keep));
    }
    return n;
}

export function BalanceLine({ balance_paisa }: { balance_paisa: number }) {
    return (
        <p className="mb-4 inline-block rounded-full bg-blue-50 px-3 py-1 text-sm text-slate-700">
            Current Balance: <strong>{taka(balance_paisa)}</strong>
        </p>
    );
}

export function SenderSelect({
    senders,
    rates,
    value,
    onChange,
    error,
}: {
    senders: Paginator<SenderId>;
    rates: Rates;
    value: string;
    onChange: (v: string) => void;
    error?: string;
}) {
    return (
        <label className="block text-sm">
            Sender ID <span className="text-red-600">*</span>
            <select name="sender_id" value={value} onChange={(e) => onChange(e.target.value)} className={inputClass} required={senders.data.length > 0}>
                {senders.data.length === 0 && <option value="">No approved Sender ID — contact support</option>}
                {senders.data.map((s) => (
                    <option key={s.id} value={s.id}>
                        {s.name} {s.masking ? `(masking, ${taka(rates.masking_paisa)}/segment)` : '(non-masking)'}
                    </option>
                ))}
            </select>
            {error && <span className="text-red-600">{error}</span>}
        </label>
    );
}

export function senderLabel(senders: Paginator<SenderId>, senderId: string): string {
    const sender = senders.data.find((s) => String(s.id) === senderId);
    return sender ? `${sender.name}${sender.masking ? ' (masking)' : ''}` : (senders.data[0] ? `${senders.data[0].name}${senders.data[0].masking ? ' (masking)' : ''}` : 'No approved Sender ID');
}

export function ScheduleFields({ error }: { error?: string }) {
    const [type, setType] = useState('now');
    return (
        <div className="grid gap-3 sm:grid-cols-2">
            <label className="block text-sm">
                Select SMS schedule
                <select name="schedule_type" value={type} onChange={(e) => setType(e.target.value)} className={inputClass}>
                    <option value="now">Send Now</option>
                    <option value="schedule">Schedule SMS</option>
                </select>
            </label>
            {type === 'schedule' && (
                <label className="block text-sm">
                    Schedule SMS (date & time)
                    <input type="datetime-local" name="scheduled_at" required className={inputClass} />
                    {error && <span className="text-red-600">{error}</span>}
                </label>
            )}
        </div>
    );
}

export function RangeFields({
    total,
    start,
    end,
    setStart,
    setEnd,
}: {
    total?: number;
    start?: number;
    end?: number;
    setStart?: (n: number) => void;
    setEnd?: (n: number) => void;
}) {
    const [localStart, setLocalStart] = useState(0);
    const [localEnd, setLocalEnd] = useState(0);
    const s = start ?? localStart;
    const e = end ?? localEnd;
    const preview = total !== undefined ? rangedCount(total, s, e) : null;
    return (
        <div>
            <div className="grid grid-cols-2 gap-3">
                <label className="block text-sm">
                    Range Start
                    <input
                        type="number"
                        name="range_start"
                        min={1}
                        placeholder="1"
                        value={s || ''}
                        onChange={(ev) => (setStart ?? setLocalStart)(Number(ev.target.value) || 0)}
                        className={inputClass}
                    />
                </label>
                <label className="block text-sm">
                    Range End
                    <input
                        type="number"
                        name="range_end"
                        min={1}
                        placeholder="All"
                        value={e || ''}
                        onChange={(ev) => (setEnd ?? setLocalEnd)(Number(ev.target.value) || 0)}
                        className={inputClass}
                    />
                </label>
            </div>
            {preview !== null && total !== undefined && total > 0 && (
                <p className="mt-1 text-sm text-slate-600">
                    Sends to {preview} of {total} contacts
                </p>
            )}
        </div>
    );
}

/** PHP SMS Type radio (Text / Unicode), auto-following the body encoding. */
export function SmsTypeRadio({ body }: { body: string }) {
    const detected = analyze(body).encoding === 'ucs2' ? 'unicode' : 'text';
    const [type, setType] = useState('text');
    const [touched, setTouched] = useState(false);
    useEffect(() => {
        if (!touched) setType(detected);
    }, [detected, touched]);
    return (
        <fieldset className="text-sm">
            <legend className="mb-1">SMS Type</legend>
            <div className="flex flex-wrap gap-4">
                <label className="flex items-center gap-1">
                    <input
                        type="radio"
                        name="sms_type"
                        value="text"
                        checked={type === 'text'}
                        onChange={() => {
                            setType('text');
                            setTouched(true);
                        }}
                    />{' '}
                    Text (English, 160 char/SMS)
                </label>
                <label className="flex items-center gap-1">
                    <input
                        type="radio"
                        name="sms_type"
                        value="unicode"
                        checked={type === 'unicode'}
                        onChange={() => {
                            setType('unicode');
                            setTouched(true);
                        }}
                    />{' '}
                    Unicode (Bangla, 70 char/SMS)
                </label>
            </div>
            {body !== '' && type !== detected && (
                <p className="mt-1 text-amber-700">
                    This message is actually {detected === 'unicode' ? 'Unicode' : 'Text'} — — cost will be calculated accordingly.
                </p>
            )}
        </fieldset>
    );
}

export function BodyField({
    body,
    setBody,
    templates,
    recipientCount,
    ratePaisa,
    error,
}: {
    body: string;
    setBody: (v: string) => void;
    templates: Paginator<SmsTemplate>;
    recipientCount: number;
    ratePaisa: number;
    error?: string;
}) {
    const [templateOpen, setTemplateOpen] = useState(false);
    const estimate = useMemo(() => {
        const a = analyze(body);
        return { ...a, cost: a.segments * recipientCount * ratePaisa };
    }, [body, recipientCount, ratePaisa]);

    return (
        <>
            <SmsTypeRadio body={body} />
            <div>
                <div className="mb-1 flex items-center justify-between">
                    <span className="text-sm">Message Content</span>
                    <button
                        type="button"
                        onClick={() => setTemplateOpen(true)}
                        className="text-sm text-[#4876FF] underline"
                    >
                        Insert SMS Template
                    </button>
                </div>
                <textarea
                    name="body"
                    required
                    rows={5}
                    value={body}
                    onChange={(e) => setBody(e.target.value)}
                    placeholder="Enter your message content here."
                    className={inputClass}
                />
                {error && <span className="text-red-600">{error}</span>}
            </div>
            <p className="rounded bg-slate-50 px-3 py-2 text-sm text-slate-700">
                {estimate.encoding === 'ucs2' ? 'Unicode' : 'English (Text)'} · {estimate.units} characters ·{' '}
                {estimate.perSms} char/SMS · {estimate.segments} SMS/segment · {recipientCount} recipients · Estimated
                Cost {taka(estimate.cost)}
            </p>
            {templateOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" role="dialog" aria-modal="true">
                    <div className="max-h-[85vh] w-full max-w-2xl overflow-auto rounded-lg bg-white p-5 shadow-xl">
                        <div className="mb-3 flex items-center justify-between">
                            <h2 className="font-semibold">Insert SMS Template</h2>
                            <button type="button" onClick={() => setTemplateOpen(false)} className="text-slate-500 underline">
                                Close
                            </button>
                        </div>
                        {templates.data.length === 0 ? (
                            <p className="text-sm text-slate-600">
                                No active template. <Link href="/templates" className="text-[#4876FF] underline">Create a template</Link>
                            </p>
                        ) : (
                            <div className="overflow-x-auto"><table className="w-full min-w-[560px] text-left text-sm">
                                <thead className="border-b border-slate-300 bg-slate-200">
                                    <tr>
                                        <th className="px-3 py-2">SL</th>
                                        <th className="px-3 py-2">Name</th>
                                        <th className="px-3 py-2">Texts</th>
                                        <th className="px-3 py-2">Action</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {templates.data.map((t, i) => (
                                        <tr key={t.id} className="border-b border-slate-100 align-top">
                                            <td className="px-3 py-2">{i + 1}</td>
                                            <td className="px-3 py-2 font-medium">{t.name}</td>
                                            <td className="max-w-md px-3 py-2 whitespace-pre-wrap">{t.text}</td>
                                            <td className="px-3 py-2">
                                                <button
                                                    type="button"
                                                    className="text-emerald-700 underline"
                                                    onClick={() => {
                                                        setBody(t.text);
                                                        setTemplateOpen(false);
                                                    }}
                                                >
                                                    Use
                                                </button>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table></div>
                        )}
                    </div>
                </div>
            )}
        </>
    );
}

export interface ConfirmInfo {
    balance_paisa: number;
    sender: string;
    recipientCount: number;
    body: string;
    ratePaisa: number;
}

/**
 * Cancel + Send buttons with the PHP confirm modal. Render inside the
 * page's <Form>: Send opens the modal, the modal's confirm button is
 * the actual submit.
 */
export function SendActions({
    label,
    processing,
    cancelHref,
    confirm,
    canSend,
}: {
    label: string;
    processing: boolean;
    cancelHref: string;
    confirm: ConfirmInfo;
    canSend: boolean;
}) {
    const [open, setOpen] = useState(false);
    const a = analyze(confirm.body);
    const cost = a.segments * confirm.recipientCount * confirm.ratePaisa;
    const rows: [string, string][] = [
        ['Current Balance', taka(confirm.balance_paisa)],
        ['Estimated Cost', taka(cost)],
        ['New Balance', taka(confirm.balance_paisa - cost)],
        ['Sender ID', confirm.sender],
        ['Recipients', String(confirm.recipientCount)],
        ['SMS Parts (segment)', String(a.segments)],
        ['Rate / segment', taka(confirm.ratePaisa)],
        ['Characters', `${a.units} (${a.perSms} char/SMS, ${a.encoding === 'ucs2' ? 'Unicode' : 'Text'})`],
    ];
    return (
        <>
            <div className="flex flex-wrap items-center gap-3">
                <Link
                    href={cancelHref}
                    className="rounded-md border border-slate-300 px-4 py-2 text-sm text-slate-700 hover:bg-slate-50"
                >
                    Cancel
                </Link>
                <button
                    type="button"
                    disabled={processing || !canSend}
                    onClick={() => setOpen(true)}
                    className={buttonClass}
                >
                    {label}
                </button>
                {!canSend && <span className="text-sm text-slate-500">Enter recipients and a message to enable Send.</span>}
            </div>
            {open && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" role="dialog" aria-modal="true">
                    <div className="max-h-[85vh] w-full max-w-lg overflow-auto rounded-lg bg-white p-5 shadow-xl">
                        <h2 className="mb-3 font-semibold">Confirm Sending SMS</h2>
                        <dl className="space-y-1 text-sm">
                            {rows.map(([k, v]) => (
                                <div key={k} className="flex justify-between gap-4">
                                    <dt className="text-slate-500">{k}</dt>
                                    <dd className="font-medium">{v}</dd>
                                </div>
                            ))}
                        </dl>
                        <p className="mt-3 rounded bg-slate-50 px-3 py-2 text-sm whitespace-pre-wrap">{confirm.body}</p>
                        {cost > confirm.balance_paisa && (
                            <p className="mt-2 text-sm text-red-600">
                                Insufficient balance — please <Link href="/billing" className="underline">recharge</Link> first.
                            </p>
                        )}
                        <div className="mt-4 flex flex-wrap gap-3">
                            <button
                                type="button"
                                onClick={() => setOpen(false)}
                                className="rounded-md border border-slate-300 px-4 py-2 text-sm text-slate-700 hover:bg-slate-50"
                            >
                                Cancel
                            </button>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Confirm &amp; Send
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </>
    );
}

export function useSenderRate(senders: Paginator<SenderId>, rates: Rates, senderId: string): number {
    const sender = senders.data.find((s) => String(s.id) === senderId);
    return sender?.masking ? rates.masking_paisa : rates.non_masking_paisa;
}
