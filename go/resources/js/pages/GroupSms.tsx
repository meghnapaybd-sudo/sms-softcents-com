import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { cardClass, inputClass } from '../components/Layout';
import type { ContactGroup, Paginator } from '../types';
import {
    BalanceLine,
    BodyField,
    RangeFields,
    ScheduleFields,
    SendActions,
    SenderSelect,
    rangedCount,
    senderLabel,
    useSenderRate,
} from './SendFields';
import type { SendPageProps } from './SendFields';

interface Props extends SendPageProps {
    groups: Paginator<ContactGroup>;
}

export default function GroupSms({ senders, templates, rates, balance_paisa, groups }: Props) {
    const [body, setBody] = useState('');
    const [senderId, setSenderId] = useState(senders.data[0] ? String(senders.data[0].id) : '');
    const [groupId, setGroupId] = useState('');
    const [rangeStart, setRangeStart] = useState(0);
    const [rangeEnd, setRangeEnd] = useState(0);
    const rate = useSenderRate(senders, rates, senderId);
    const group = groups.data.find((g) => String(g.id) === groupId);
    const recipientCount = rangedCount(group?.contacts_count ?? 0, rangeStart, rangeEnd);

    return (
        <Layout title="Group SMS">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <BalanceLine balance_paisa={balance_paisa} />
                {groups.data.length === 0 && (
                    <p className="mb-4 rounded bg-amber-50 px-3 py-2 text-sm text-amber-900">
                        No contact group yet. First create a group in{' '}
                        <Link href="/contact-groups" className="underline">Manage Groups</Link>, then{' '}
                        <Link href="/contacts/create" className="underline">add contacts</Link>.
                    </p>
                )}
                <Form action="/group-sms" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <SenderSelect senders={senders} rates={rates} value={senderId} onChange={setSenderId} error={errors.sender_id} />
                            <label className="block text-sm">
                                Select Group
                                <select
                                    name="group_id"
                                    required
                                    value={groupId}
                                    onChange={(e) => setGroupId(e.target.value)}
                                    className={inputClass}
                                >
                                    <option value="">— Select Group —</option>
                                    {groups.data.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name} ({g.contacts_count ?? 0} contacts)
                                        </option>
                                    ))}
                                </select>
                                {errors.group_id && <span className="text-red-600">{errors.group_id}</span>}
                            </label>
                            <RangeFields
                                total={group?.contacts_count ?? 0}
                                start={rangeStart}
                                end={rangeEnd}
                                setStart={setRangeStart}
                                setEnd={setRangeEnd}
                            />
                            <ScheduleFields error={errors.scheduled_at} />
                            <BodyField
                                body={body}
                                setBody={setBody}
                                templates={templates}
                                recipientCount={recipientCount}
                                ratePaisa={rate}
                                error={errors.body}
                            />
                            <SendActions
                                label="Send Group SMS"
                                processing={processing}
                                cancelHref="/campaigns"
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
