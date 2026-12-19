import { Form } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { cardClass, inputClass } from '../components/Layout';
import {
    BalanceLine,
    BodyField,
    RangeFields,
    ScheduleFields,
    SendActions,
    SenderSelect,
    countNumbers,
    rangedCount,
    senderLabel,
    useSenderRate,
} from './SendFields';
import type { SendPageProps } from './SendFields';

function downloadExample() {
    const blob = new Blob(['Number\n01712345678\n01912345678\n8801812345678\n'], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'bulk-sms-example.csv';
    a.click();
    URL.revokeObjectURL(url);
}

export default function BulkSms({ senders, templates, rates, balance_paisa }: SendPageProps) {
    const [body, setBody] = useState('');
    const [recipients, setRecipients] = useState('');
    const [senderId, setSenderId] = useState(senders.data[0] ? String(senders.data[0].id) : '');
    const [fileName, setFileName] = useState('');
    const [fileCount, setFileCount] = useState(0);
    const [rangeStart, setRangeStart] = useState(0);
    const [rangeEnd, setRangeEnd] = useState(0);
    const rate = useSenderRate(senders, rates, senderId);
    const total = countNumbers(recipients) + fileCount;
    const recipientCount = rangedCount(total, rangeStart, rangeEnd);

    return (
        <Layout title="Bulk SMS">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <BalanceLine balance_paisa={balance_paisa} />
                <Form action="/bulk-sms" method="post" encType="multipart/form-data" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <SenderSelect senders={senders} rates={rates} value={senderId} onChange={setSenderId} error={errors.sender_id} />
                            <ScheduleFields error={errors.scheduled_at} />
                            <label className="block text-sm">
                                Enter Numbers (many numbers — separate by comma or new line)
                                <textarea
                                    name="recipients"
                                    rows={6}
                                    value={recipients}
                                    onChange={(e) => setRecipients(e.target.value)}
                                    placeholder={'01712345678\n01912345678\n8801812345678'}
                                    className={inputClass}
                                />
                                {errors.recipients && <span className="text-red-600">{errors.recipients}</span>}
                            </label>
                            <div className="text-sm">
                                <label className="block">
                                    Upload file (.csv/.ods/.xlsx/.xls)
                                    <input
                                        type="file"
                                        name="file"
                                        accept=".csv,.txt,.ods,.xlsx,.xls"
                                        onChange={async (e) => {
                                            const file = e.target.files?.[0];
                                            setFileName(file?.name ?? '');
                                            setFileCount(0);
                                            if (file && /\.(csv|txt)$/i.test(file.name)) {
                                                // Live count for text files; spreadsheets
                                                // are counted server-side on submit.
                                                setFileCount(countNumbers(await file.text()));
                                            }
                                        }}
                                        className={inputClass}
                                    />
                                </label>
                                <button type="button" onClick={downloadExample} className="mt-1 text-[#4876FF] underline">
                                    Download Example File
                                </button>
                                {fileName && (
                                    <span className="ml-2 text-slate-600">
                                        Selected file: {fileName}
                                        {fileCount > 0 ? ` — ${fileCount} numbers found` : ' — numbers will be counted on the server'}
                                    </span>
                                )}
                                {errors.file && <span className="block text-red-600">{errors.file}</span>}
                            </div>
                            <RangeFields
                                total={total}
                                start={rangeStart}
                                end={rangeEnd}
                                setStart={setRangeStart}
                                setEnd={setRangeEnd}
                            />
                            <BodyField
                                body={body}
                                setBody={setBody}
                                templates={templates}
                                recipientCount={recipientCount}
                                ratePaisa={rate}
                                error={errors.body}
                            />
                            <SendActions
                                label="Send Bulk SMS"
                                processing={processing}
                                cancelHref="/campaigns"
                                canSend={(recipientCount > 0 || fileName !== '') && body.trim() !== ''}
                                confirm={{
                                    balance_paisa,
                                    sender: senderLabel(senders, senderId),
                                    recipientCount,
                                    body,
                                    ratePaisa: rate,
                                }}
                            />
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
