import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from './Layout';
import type { Paginator } from '../types';

export interface WebsiteKind {
    type: string;
    base: string;
    title: string;
    singular: string;
    title_label: string;
    body_label: string;
    excerpt_label: string;
    has_slug: boolean;
}

export interface WebsiteItem {
    id: number;
    type: string;
    slug: string;
    title: string;
    excerpt?: string | null;
    body?: string | null;
    image?: string | null;
    meta_title?: string | null;
    meta_description?: string | null;
    tags?: string | null;
    satisfy_about?: string | null;
    star?: number;
    sort_order?: number;
    status: boolean;
    created_at?: string;
}

const websiteLinks = [
    { href: '/admin/blogs', label: 'Manage Blogs' },
    { href: '/admin/faqs', label: 'Manage FAQs' },
    { href: '/admin/services', label: 'Services' },
    { href: '/admin/testimonials', label: 'Testimonials' },
    { href: '/admin/website-settings', label: 'Manage Pages' },
];

function WebsiteNav({ base }: { base: string }) {
    return (
        <div className="mb-4 flex flex-wrap gap-3 text-sm">
            {websiteLinks.map((l) => (
                <Link
                    key={l.href}
                    href={l.href}
                    className={l.href === base ? 'font-semibold text-slate-900 underline' : 'text-[#4876FF] underline'}
                >
                    {l.label}
                </Link>
            ))}
        </div>
    );
}

interface ListProps {
    kind: WebsiteKind;
    items: Paginator<WebsiteItem>;
    search: string;
    status: string;
}

export function WebsiteList({ kind, items, search, status }: ListProps) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title={kind.title}>
            <WebsiteNav base={kind.base} />
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Link href={`${kind.base}/create`} className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">
                    + Create {kind.singular}
                </Link>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => {
                        if (confirm(`Delete ${selected.length} selected ${kind.singular}(s)?`)) {
                            router.post(`${kind.base}/delete-all`, { ids: selected });
                        }
                    }}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            <Form action={kind.base} method="get" className="mb-4 flex flex-wrap gap-2">
                <input name="search" defaultValue={search} placeholder="Search..." className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Status</option>
                    <option value="1">Active (Published)</option>
                    <option value="0">Deactive (Draft)</option>
                </select>
                <button type="submit" className={buttonClass}>
                    Search
                </button>
            </Form>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Image</th>
                            {kind.type === 'testimonial' && <th className="px-4 py-2">Satisfy About</th>}
                            {kind.type === 'testimonial' && <th className="px-4 py-2">Stars</th>}
                            <th className="px-4 py-2">{kind.title_label}</th>
                            {kind.has_slug && <th className="px-4 py-2">Slug</th>}
                            <th className="px-4 py-2">{kind.body_label}</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.data.map((item, i) => (
                            <tr key={item.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(item.id)} onChange={() => toggle(item.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    {item.image ? <img src={item.image} alt="" className="h-10 w-14 rounded object-cover" /> : '—'}
                                </td>
                                {kind.type === 'testimonial' && <td className="px-4 py-2">{item.satisfy_about ?? '—'}</td>}
                                {kind.type === 'testimonial' && <td className="px-4 py-2">{item.star ?? 0}</td>}
                                <td className="min-w-48 px-4 py-2">
                                    <strong>{item.title}</strong>
                                    {item.excerpt && <span className="block max-w-md truncate text-xs text-slate-400">{item.excerpt}</span>}
                                </td>
                                {kind.has_slug && <td className="max-w-56 px-4 py-2 break-all">{item.slug}</td>}
                                <td className="max-w-xs truncate px-4 py-2">{item.body ?? '—'}</td>
                                <td className="px-4 py-2">
                                    <button
                                        type="button"
                                        onClick={() => router.post(`${kind.base}/${item.id}/status`)}
                                        className={`rounded-full px-2 py-0.5 text-xs font-medium ${item.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}
                                    >
                                        {item.status ? 'Active' : 'Deactive'}
                                    </button>
                                </td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Link href={`${kind.base}/${item.id}/edit`} className="text-[#4876FF] underline">
                                            Edit
                                        </Link>
                                        {kind.type === 'blog' && (
                                            <Link href={`/admin/comments?blog_id=${item.id}`} className="text-[#4876FF] underline">
                                                Comment
                                            </Link>
                                        )}
                                        {kind.type === 'faq' && (
                                            <details>
                                                <summary className="cursor-pointer text-[#4876FF] underline">View Details</summary>
                                                <span className="block max-w-md whitespace-pre-wrap">
                                                    Question: {item.title}
                                                    {'\n'}Answer: {item.body ?? '—'}
                                                    {'\n'}Status: {item.status ? 'Active' : 'InActive'}
                                                </span>
                                            </details>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (confirm(`Delete ${item.title}?`)) router.delete(`${kind.base}/${item.id}`);
                                            }}
                                            className="text-red-600 underline"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {items.data.length === 0 && (
                            <tr>
                                <td colSpan={10} className="px-4 py-6 text-center text-slate-500">
                                    No {kind.singular} found. Use Create {kind.singular} to add one.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={items.prev_page_url} next={items.next_page_url} />
        </Layout>
    );
}

function WebsiteForm({ kind, item }: { kind: WebsiteKind; item?: WebsiteItem }) {
    const editing = Boolean(item);
    return (
        <div className={`${cardClass} max-w-3xl`}>
            <Form
                action={editing ? `${kind.base}/${item!.id}` : kind.base}
                method={editing ? 'put' : 'post'}
                className="space-y-3"
            >
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label className="mb-1 block text-sm">{kind.title_label} *</label>
                            <input name="title" required defaultValue={item?.title ?? ''} placeholder={`Enter ${kind.title_label}`} className={inputClass} />
                            {errors.title && <span className="block text-sm text-red-600">{errors.title}</span>}
                        </div>
                        {kind.has_slug && (
                            <div>
                                <label className="mb-1 block text-sm">Slug (leave blank to use title)</label>
                                <input name="slug" defaultValue={item?.slug ?? ''} placeholder="slug" className={inputClass} />
                                {errors.slug && <span className="block text-sm text-red-600">{errors.slug}</span>}
                            </div>
                        )}
                        <div>
                            <label className="mb-1 block text-sm">{kind.excerpt_label}</label>
                            <input name="excerpt" defaultValue={item?.excerpt ?? ''} className={inputClass} />
                            {errors.excerpt && <span className="block text-sm text-red-600">{errors.excerpt}</span>}
                        </div>
                        <div>
                            <label className="mb-1 block text-sm">{kind.body_label}</label>
                            <textarea name="body" rows={7} defaultValue={item?.body ?? ''} placeholder={`Enter ${kind.body_label}`} className={inputClass} />
                            {errors.body && <span className="block text-sm text-red-600">{errors.body}</span>}
                        </div>
                        {kind.type === 'blog' && (
                            <>
                                <div>
                                    <label className="mb-1 block text-sm">Tags</label>
                                    <input name="tags" defaultValue={item?.tags ?? ''} placeholder="Enter tags name" className={inputClass} />
                                </div>
                                <h3 className="font-semibold">SEO Meta Tags</h3>
                                <div>
                                    <label className="mb-1 block text-sm">Meta Title</label>
                                    <input name="meta_title" defaultValue={item?.meta_title ?? ''} placeholder="Enter Title" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Meta Description</label>
                                    <textarea name="meta_description" rows={2} defaultValue={item?.meta_description ?? ''} placeholder="Enter meta Description" className={inputClass} />
                                </div>
                            </>
                        )}
                        {kind.type === 'testimonial' && (
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="mb-1 block text-sm">Satisfy About</label>
                                    <input name="satisfy_about" defaultValue={item?.satisfy_about ?? ''} placeholder="Enter Satisfy About" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Stars</label>
                                    <select name="star" defaultValue={String(item?.star ?? 5)} className={inputClass}>
                                        {[1, 2, 3, 4, 5].map((s) => (
                                            <option key={s} value={s}>{s}</option>
                                        ))}
                                    </select>
                                </div>
                            </div>
                        )}
                        <div className="grid gap-3 sm:grid-cols-3">
                            <div>
                                <label className="mb-1 block text-sm">Image (path/URL)</label>
                                <input name="image" defaultValue={item?.image ?? ''} placeholder="uploads/... or https://..." className={inputClass} />
                                {errors.image && <span className="block text-sm text-red-600">{errors.image}</span>}
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">Sort Order</label>
                                <input name="sort_order" type="number" defaultValue={item?.sort_order ?? 0} className={inputClass} />
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">Status</label>
                                <select name="status" defaultValue={item && !item.status ? '0' : '1'} className={inputClass}>
                                    <option value="1">Active (Published)</option>
                                    <option value="0">Deactive (Draft)</option>
                                </select>
                            </div>
                        </div>
                        <div className="flex flex-wrap gap-3">
                            <button type="submit" disabled={processing} className={buttonClass}>
                                {editing ? 'Update' : 'Save'}
                            </button>
                            <Link href={kind.base} className="inline-flex items-center text-sm text-slate-600 underline">
                                Cancel — {kind.title}
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </div>
    );
}

export function WebsiteCreate({ kind }: { kind: WebsiteKind }) {
    return (
        <Layout title={`Create ${kind.singular}`}>
            <WebsiteNav base={kind.base} />
            <WebsiteForm kind={kind} />
        </Layout>
    );
}

export function WebsiteEdit({ kind, item }: { kind: WebsiteKind; item: WebsiteItem }) {
    return (
        <Layout title={`Edit ${kind.singular}: ${item.title}`}>
            <WebsiteNav base={kind.base} />
            <WebsiteForm kind={kind} item={item} />
        </Layout>
    );
}
