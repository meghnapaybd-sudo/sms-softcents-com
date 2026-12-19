import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { CmsItem, Paginator } from '../types';

const GREEN =
    'inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2';

export default function AdminCms({ items }: { items: Paginator<CmsItem> | CmsItem[] }) {
    const rows = Array.isArray(items) ? items : (items?.data ?? []);
    const paginator = Array.isArray(items) ? null : items;
    return (
        <Layout title="CMS (Pages, Blogs, FAQs, Services)">
            <div className="mb-4">
                <a href="#add-cms-item" className={GREEN}>
                    + Add New Item
                </a>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Type</th>
                            <th className="px-4 py-2">Title</th>
                            <th className="px-4 py-2">Slug</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((item, i) => (
                            <tr key={item.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{item.type}</td>
                                <td className="min-w-48 px-4 py-2">
                                    <strong>{item.title}</strong>
                                </td>
                                <td className="max-w-56 px-4 py-2 break-all">{item.slug}</td>
                                <td className="px-4 py-2 whitespace-nowrap">
                                    <span
                                        className={`rounded-full px-2 py-0.5 text-xs font-medium ${item.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}
                                    >
                                        {item.status ? 'Published' : 'Draft'}
                                    </span>
                                </td>
                                <td className="px-4 py-2">
                                    <Form action={`/admin/cms/${item.id}`} method="delete">
                                        <button type="submit" className="text-red-600 underline">
                                            Delete
                                        </button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {rows.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-4 py-6 text-center text-slate-500">
                                    No CMS items found.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            {paginator && <Pagination prev={paginator.prev_page_url} next={paginator.next_page_url} />}

            <div id="add-cms-item" className={`${cardClass} mt-6 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Add New Item</h2>
                <Form action="/admin/cms" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <label className="block text-sm">
                                    Type
                                    <select name="type" className={inputClass} defaultValue="blog">
                                        <option value="page">Page</option>
                                        <option value="blog">Blog</option>
                                        <option value="faq">FAQ</option>
                                        <option value="service">Service</option>
                                        <option value="testimonial">Testimonial</option>
                                    </select>
                                </label>
                                <label className="block text-sm">
                                    Slug (leave blank to use title)
                                    <input name="slug" placeholder="Slug (leave blank to use title)" className={inputClass} />
                                </label>
                            </div>
                            <label className="block text-sm">
                                Title *
                                <input name="title" required placeholder="Title" className={inputClass} />
                            </label>
                            {errors.title && <span className="block text-sm text-red-600">{errors.title}</span>}
                            <label className="block text-sm">
                                Excerpt
                                <input name="excerpt" placeholder="Excerpt" className={inputClass} />
                            </label>
                            <label className="block text-sm">
                                Body
                                <textarea name="body" placeholder="Body" className={inputClass} rows={6} />
                            </label>
                            <label className="flex items-center gap-2 text-sm">
                                <input type="checkbox" name="status" value="true" defaultChecked /> Published
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Save
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
