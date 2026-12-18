import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { CmsItem } from '../types';

export default function AdminCms({ items }: { items: CmsItem[] }) {
    return (
        <Layout title="CMS (Pages, Blogs, FAQs, Services)">
            <div className={`${cardClass} mb-8 max-w-2xl`}>
                <h2 className="mb-3 font-semibold">নতুন Item</h2>
                <Form action="/admin/cms" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex gap-2">
                                <select name="type" className={inputClass} defaultValue="blog">
                                    <option value="page">Page</option>
                                    <option value="blog">Blog</option>
                                    <option value="faq">FAQ</option>
                                    <option value="service">Service</option>
                                    <option value="testimonial">Testimonial</option>
                                </select>
                                <input name="slug" placeholder="slug (খালি রাখলে title থেকে)" className={inputClass} />
                            </div>
                            <input name="title" required placeholder="Title" className={inputClass} />
                            {errors.title && <span className="text-sm text-red-600">{errors.title}</span>}
                            <input name="excerpt" placeholder="Excerpt" className={inputClass} />
                            <textarea name="body" placeholder="Body" className={inputClass} rows={6} />
                            <label className="flex items-center gap-2 text-sm">
                                <input type="checkbox" name="status" value="true" defaultChecked /> Published
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>Save করুন</button>
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b bg-slate-50"><tr><th className="px-4 py-2">Type</th><th>Title</th><th>Slug</th><th>Status</th><th></th></tr></thead>
                    <tbody>
                        {items.map((item) => (
                            <tr key={item.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{item.type}</td>
                                <td>{item.title}</td><td>{item.slug}</td>
                                <td>{item.status ? 'Published' : 'Draft'}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/admin/cms/${item.id}`} method="delete">
                                        <button type="submit" className="text-red-600 underline">মুছুন</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {items.length === 0 && <tr><td colSpan={5} className="px-4 py-6 text-center text-slate-500">কোনো CMS item নেই।</td></tr>}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
