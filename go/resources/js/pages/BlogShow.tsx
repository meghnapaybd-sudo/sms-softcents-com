import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { BlogComment, CmsItem } from '../types';

interface Props {
    item: CmsItem;
    comments?: BlogComment[];
}

export default function BlogShow({ item, comments = [] }: Props) {
    const topLevel = comments.filter((c) => !c.comment_id);
    const replies = (id: number) => comments.filter((c) => c.comment_id === id);

    return (
        <Layout title={item.title}>
            <div className={`${cardClass} max-w-3xl`}>
                {item.excerpt && <p className="mb-4 break-words text-slate-600">{item.excerpt}</p>}
                <article className="break-words whitespace-pre-wrap text-slate-800">
                    {item.body?.trim() ? item.body : 'This post has no content yet.'}
                </article>
            </div>
            <Link href="/blogs" className="mt-6 inline-block text-sm font-medium text-[#4876FF] hover:underline">
                ← Back to Blogs
            </Link>

            <section className="mt-10 max-w-3xl">
                <h2 className="mb-4 text-lg font-semibold">Comments ({comments.length})</h2>
                <div className="space-y-4">
                    {topLevel.map((c) => (
                        <div key={c.id} className="rounded-lg border border-slate-200 bg-white p-4">
                            <strong className="break-words">{c.name}</strong>
                            <span className="ml-2 text-xs text-slate-400">{c.created_at}</span>
                            <p className="mt-1 text-sm break-words whitespace-pre-wrap text-slate-700">{c.comment}</p>
                            {replies(c.id).map((reply) => (
                                <div key={reply.id} className="mt-3 border-l-2 border-slate-200 pl-4">
                                    <strong className="break-words">{reply.name}</strong>
                                    <span className="ml-2 text-xs text-slate-400">{reply.created_at}</span>
                                    <p className="mt-1 text-sm break-words whitespace-pre-wrap text-slate-700">
                                        {reply.comment}
                                    </p>
                                </div>
                            ))}
                        </div>
                    ))}
                    {comments.length === 0 && <p className="text-slate-500">No comments yet.</p>}
                </div>

                <div className={`${cardClass} mt-8`}>
                    <Form action={`/blogs/${item.slug}/comments`} method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <h3 className="font-semibold">Write a Comment</h3>
                                <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                                    <input name="name" required placeholder="Your name" autoComplete="name" className={inputClass} />
                                    <input name="email" type="email" required placeholder="Email" autoComplete="email" className={inputClass} />
                                </div>
                                <textarea name="comment" required rows={4} placeholder="Your comment" className={inputClass} />
                                {Object.values(errors).map((e) => (
                                    <span key={e} className="block text-sm text-red-600">{e}</span>
                                ))}
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Post Comment
                                </button>
                                <p className="text-xs text-slate-500">
                                    Your comment will appear after approval.
                                </p>
                            </>
                        )}
                    </Form>
                </div>
            </section>
        </Layout>
    );
}
