import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, imageUrl, inputClass } from '../components/Layout';
import { Badge, PageHead } from '../components/ResellerChild';

interface WhiteLabelUser {
    company_name?: string | null;
    white_label_title?: string | null;
    white_label_logo?: string | null;
    white_label_favicon?: string | null;
    white_label_phone?: string | null;
    white_label_email?: string | null;
    white_label_footer?: string | null;
    custom_domain?: string | null;
}

export default function WhiteLabel({ user }: { user: WhiteLabelUser }) {
    const logoPreview = imageUrl(user.white_label_logo);
    const faviconPreview = imageUrl(user.white_label_favicon);
    return (
        <Layout title="White Label Settings">
            <PageHead icon="cog" title="White Label Branding" />
            <div className={`${cardClass} max-w-xl`}>
                <Form action="/reseller/white-label" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">Company / Brand Name
                                <input name="company_name" defaultValue={user.company_name ?? ''} placeholder="e.g. My SMS Brand" className={inputClass} />
                            </label>
                            {errors.company_name && <span className="text-sm text-red-600">{errors.company_name}</span>}
                            <label className="block text-sm">White Label Portal Title
                                <input name="white_label_title" defaultValue={user.white_label_title ?? ''} placeholder="Brand title" className={inputClass} />
                            </label>
                            <div className="space-y-1">
                                <label className="block text-sm">Custom Brand Logo</label>
                                <input name="white_label_logo" defaultValue={user.white_label_logo ?? ''} placeholder="Logo path/URL (leave blank to keep current)" className={inputClass} />
                                <div className="flex items-center gap-3">
                                    {logoPreview && <img src={logoPreview} alt="Logo" className="h-10 max-w-32 object-contain" />}
                                    <input name="white_label_logo_file" type="file" aria-label="Logo upload"
                                        accept="image/jpeg,image/png,image/gif,image/bmp,image/webp" className={inputClass} />
                                </div>
                                {errors.white_label_logo_file && <span className="text-sm text-red-600">{errors.white_label_logo_file}</span>}
                            </div>
                            <div className="space-y-1">
                                <label className="block text-sm">Custom Favicon</label>
                                <input name="white_label_favicon" defaultValue={user.white_label_favicon ?? ''} placeholder="Favicon path/URL (leave blank to keep current)" className={inputClass} />
                                <div className="flex items-center gap-3">
                                    {faviconPreview && <img src={faviconPreview} alt="Favicon" className="h-8 w-8 object-contain" />}
                                    <input name="white_label_favicon_file" type="file" aria-label="Favicon upload"
                                        accept="image/png,image/jpeg,image/gif,image/webp,.ico" className={inputClass} />
                                </div>
                                {errors.white_label_favicon_file && <span className="text-sm text-red-600">{errors.white_label_favicon_file}</span>}
                            </div>
                            <p className="text-xs text-slate-500">Logo maximum 2MB, favicon maximum 1MB (PNG/JPG/GIF/WebP/ICO).</p>
                            <label className="block text-sm">Support Phone
                                <input name="white_label_phone" defaultValue={user.white_label_phone ?? ''} placeholder="Phone" className={inputClass} />
                            </label>
                            <label className="block text-sm">Support Email
                                <input name="white_label_email" type="email" defaultValue={user.white_label_email ?? ''} placeholder="Email" className={inputClass} />
                            </label>
                            {errors.white_label_email && <span className="text-sm text-red-600">{errors.white_label_email}</span>}
                            <label className="block text-sm">Custom Domain <Badge tone="blue">CNAME</Badge> <Badge tone="slate">A</Badge>
                                <input name="custom_domain" defaultValue={user.custom_domain ?? ''} placeholder="Custom domain (sms.example.com)" className={inputClass} />
                                <span className="text-xs text-slate-500">Point a CNAME (or A) record in your domain DNS to this portal, then enter the domain here.</span>
                            </label>
                            {errors.custom_domain && <span className="text-sm text-red-600">{errors.custom_domain}</span>}
                            <label className="block text-sm">Footer &amp; Copyright Text
                                <textarea name="white_label_footer" defaultValue={user.white_label_footer ?? ''} placeholder="Footer text" className={inputClass} rows={3} />
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>Save White-Label Branding</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
