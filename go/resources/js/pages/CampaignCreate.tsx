import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { cardClass, inputClass } from '../components/Layout';
import type { CampaignList, ContactGroup, Paginator } from '../types';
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

interface Props extends SendPageProps {
    groups: Paginator<ContactGroup>;
    recipient_lists?: CampaignList[];
    selected_list_id?: number;
}

export default function CampaignCreate({ senders, templates, rates, balance_paisa, groups, recipient_lists = [], selected_list_id }: Props) {
    const [body, setBody] = useState('');
    const [recipients, setRecipients] = useState('');
    const [senderId, setSenderId] = useState(senders.data[0] ? String(senders.data[0].id) : '');
    const [groupId, setGroupId] = useState('');
    const [listId, setListId] = useState(selected_list_id ? String(selected_list_id) : '');
    const [rangeStart, setRangeStart] = useState(0);
    const [rangeEnd, setRangeEnd] = useState(0);
    const rate = useSenderRate(senders, rates, senderId);
    const group = groups.data.find((g) => String(g.id) === groupId);
    const list = recipient_lists.find((l) => String(l.id) === listId);
    const listCount = rangedCount(list?.total_numbers ?? 0, rangeStart, rangeEnd);
    const groupCount = rangedCount(group?.contacts_count ?? 0, rangeStart, rangeEnd);
    const recipientCount = listCount + groupCount + countNumbers(recipients);
    const rangeTotal = (list?.total_numbers ?? 0) + (group?.contacts_count ?? 0);

    return (
        <Layout title="Create Campaign">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <BalanceLine balance_paisa={balance_paisa} />
                <Form action="/campaigns" method="post" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Campaign Name
                                <input name="name" required placeholder="Campaign name" className={inputClass} />
                                {errors.name && <span className="text-red-600">{errors.name}</span>}
                            </label>
                            <SenderSelect senders={senders} rates={rates} value={senderId} onChange={setSenderId} error={errors.sender_id} />
                            <label className="block text-sm">
                                Recipients — Campaign List
                                <select name="campaign_list_id" value={listId} onChange={(e) => setListId(e.target.value)} className={inputClass}>
                                    <option value="">— No list —</option>
                                    {recipient_lists.map((l) => (
                                        <option key={l.id} value={l.id}>
                                            {l.name} - {l.total_numbers}
                                        </option>
                                    ))}
                                </select>
                                {errors.campaign_list_id && <span className="text-red-600">{errors.campaign_list_id}</span>}
                                {recipient_lists.length === 0 && (
                                    <span className="text-slate-500">
                                        No recipient list yet — <Link href="/campaigns" className="text-[#4876FF] underline">Add Campaigns</Link> to create one.
                                    </span>
                                )}
                            </label>
                            <label className="block text-sm">
                                Recipients — Contact Group
                                <select name="group_id" value={groupId} onChange={(e) => setGroupId(e.target.value)} className={inputClass}>
                                    <option value="">— No group —</option>
                                    {groups.data.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name} ({g.contacts_count ?? 0} contacts)
                                        </option>
                                    ))}
                                </select>
                                {errors.group_id && <span className="text-red-600">{errors.group_id}</span>}
                            </label>
                            <RangeFields
                                total={rangeTotal}
                                start={rangeStart}
                                end={rangeEnd}
                                setStart={setRangeStart}
                                setEnd={setRangeEnd}
                            />
                            <label className="block text-sm">
                                Or enter numbers (separate by comma or new line)
                                <textarea
                                    name="recipients"
                                    rows={4}
                                    value={recipients}
                                    onChange={(e) => setRecipients(e.target.value)}
                                    placeholder={'01712345678\n01912345678'}
                                    className={inputClass}
                                />
                                {errors.recipients && <span className="text-red-600">{errors.recipients}</span>}
                            </label>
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
                                label="Create Campaign"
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
