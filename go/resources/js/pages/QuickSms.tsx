import { Form } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { cardClass, inputClass } from '../components/Layout';
import {
    BalanceLine,
    BodyField,
    ScheduleFields,
    SendActions,
    SenderSelect,
    countNumbers,
    senderLabel,
    useSenderRate,
} from './SendFields';
import type { SendPageProps } from './SendFields';

export default function QuickSms({ senders, templates, rates, balance_paisa }: SendPageProps) {
    const [body, setBody] = useState('');
    const [recipients, setRecipients] = useState('');
    const [senderId, setSenderId] = useState(senders.data[0] ? String(senders.data[0].id) : '');
    const rate = useSenderRate(senders, rates, senderId);
    const recipientCount = countNumbers(recipients);

    return (
        <Layout title="Quick SMS">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <BalanceLine balance_paisa={balance_paisa} />
                <Form action="/quick-sms" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <SenderSelect senders={senders} rates={rates} value={senderId} onChange={setSenderId} error={errors.sender_id} />
                            <ScheduleFields error={errors.scheduled_at} />
                            <label className="block text-sm">
                                Enter Numbers
                                <textarea
                                    name="recipients"
                                    required
                                    rows={4}
                                    value={recipients}
                                    onChange={(e) => setRecipients(e.target.value)}
                                    placeholder="Please start with country code and separated by comma. Ex: 8801712345678, 8801912345678"
                                    className={inputClass}
                                />
                                {errors.recipients && <span className="text-red-600">{errors.recipients}</span>}
                            </label>
                            <BodyField
                                body={body}
                                setBody={setBody}
                                templates={templates}
                                recipientCount={recipientCount}
                                ratePaisa={rate}
                                error={errors.body}
                            />
                            <SendActions
                                label="Send SMS"
                                processing={processing}
                                cancelHref="/messages"
                                canSend={recipientCount > 0 && body.trim() !== ''}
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
