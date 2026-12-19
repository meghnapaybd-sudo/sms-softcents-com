import { Form } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { buttonClass, cardClass, imageUrl, inputClass } from '../components/Layout';

type OptionValue = Record<string, unknown>;

function str(value: OptionValue, field: string): string {
    const v = value?.[field];
    return v === undefined || v === null ? '' : String(v);
}

function Field({ label, name, value, required = false, type = 'text' }: {
    label: string; name: string; value: string; required?: boolean; type?: string;
}) {
    return (
        <label className="block text-sm">
            <span className="mb-1 block font-medium">{label}</span>
            <input name={name} type={type} required={required} defaultValue={value} className={inputClass} />
        </label>
    );
}

function ImageField({ label, name, fileName, value, accept, error }: {
    label: string; name: string; fileName: string; value: string; accept: string; error?: string;
}) {
    const preview = imageUrl(value);
    const [broken, setBroken] = useState(false);
    return (
        <div className="space-y-1">
            <Field label={`${label} path (leave blank to keep current)`} name={name} value={value} />
            <div className="flex items-center gap-3">
                {preview && !broken && <img src={preview} alt={label} onError={() => setBroken(true)} className="h-10 max-w-32 rounded border border-slate-200 bg-white object-contain p-1" />}
                <input name={fileName} type="file" accept={accept} aria-label={`${label} upload`} className={inputClass} />
            </div>
            {error && <span className="text-sm text-red-600">{error}</span>}
        </div>
    );
}

export default function AdminSettings({ general, sms_settings, manage_pages, notice }: {
    general: OptionValue; sms_settings: OptionValue; manage_pages: OptionValue; notice: OptionValue;
}) {
    const path = typeof window !== 'undefined' ? window.location.pathname : '';
    const title =
        path === '/admin/sms-settings'
            ? 'SMS Settings'
            : path === '/admin/notice'
              ? 'Notice Alert'
              : path === '/admin/website-settings'
                ? 'Website Settings'
                : 'General Settings';
    return (
        <Layout title={title}>
            <div className="grid gap-8 lg:grid-cols-2">
                <div id="general-settings" className={cardClass}>
                    <h2 className="mb-3 font-semibold">General Settings</h2>
                    <Form action="/admin/settings/general" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Title" name="title" value={str(general, 'title')} required />
                                {errors.title && <span className="text-sm text-red-600">{errors.title}</span>}
                                <Field label="E-mail" name="email" type="email" value={str(general, 'email')} />
                                <Field label="Phone" name="phone" value={str(general, 'phone')} />
                                <Field label="Copyright" name="copyright" value={str(general, 'copyright')} />
                                <Field label="Developed By" name="develop_by" value={str(general, 'develop_by')} />
                                <label className="block text-sm">
                                    <span className="mb-1 block font-medium">Footer Description</span>
                                    <textarea name="footer_desc" rows={3} defaultValue={str(general, 'footer_desc')} placeholder="Enter Footer Short Description." className={inputClass} />
                                </label>
                                <ImageField label="Backend Logo" name="logo" fileName="logo_file" value={str(general, 'logo')}
                                    accept="image/jpeg,image/png,image/gif,image/bmp,image/webp" error={errors.logo_file} />
                                <ImageField label="Favicon" name="favicon" fileName="favicon_file" value={str(general, 'favicon')}
                                    accept="image/png,image/jpeg,image/gif,image/webp,.ico" error={errors.favicon_file} />
                                <ImageField label="Frontend Logo" name="front_logo" fileName="front_logo_file" value={str(general, 'front_logo')}
                                    accept="image/jpeg,image/png,image/gif,image/bmp,image/webp" error={errors.front_logo_file} />
                                <p className="text-xs text-slate-500">Logo/front logo max 2MB, favicon max 1MB (PNG/JPG/GIF/WebP/ICO).</p>
                                <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                            </>
                        )}
                    </Form>
                </div>

                <div className="space-y-8">
                    <div id="sms-settings" className={cardClass}>
                        <h2 className="mb-3 font-semibold">SMS Settings</h2>
                        <Form action="/admin/sms-settings" method="post" className="space-y-3">
                            {({ processing }) => (
                                <>
                                    <Field label="Character per SMS (Entire Message Counts as 1 SMS)" name="text_char_per_sms" type="number" required value={str(sms_settings, 'text_char_per_sms')} />
                                    <Field label="Number of Character Allowed per Long SMS (Entire Message Comprising 1 SMS)" name="long_text_char_per_sms" type="number" required value={str(sms_settings, 'long_text_char_per_sms')} />
                                    <Field label="Unicode Character per SMS (Entire Message Counts as 1 SMS)" name="unicode_char_per_sms" type="number" required value={str(sms_settings, 'unicode_char_per_sms')} />
                                    <Field label="Unicode Character per Long SMS (Entire Message Counts as 1 SMS)" name="long_unicode_char_per_sms" type="number" required value={str(sms_settings, 'long_unicode_char_per_sms')} />
                                    <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                                </>
                            )}
                        </Form>
                    </div>

                    <div id="notice-alert" className={cardClass}>
                        <h2 className="mb-3 font-semibold">Notice Alert</h2>
                        <Form action="/admin/notice" method="post" className="space-y-3">
                            {({ processing }) => (
                                <>
                                    <Field label="Notice Title" name="title" required value={str(notice, 'title')} />
                                    <label className="block text-sm">
                                        <span className="mb-1 block font-medium">Notice Description</span>
                                        <textarea name="description" required rows={3} defaultValue={str(notice, 'description')} className={inputClass} />
                                    </label>
                                    <label className="block text-sm">
                                        <span className="mb-1 block font-medium">Status</span>
                                        <select name="status" defaultValue={str(notice, 'status') === '1' ? '1' : '0'} className={inputClass}>
                                            <option value="1">Active</option>
                                            <option value="0">Deactive</option>
                                        </select>
                                    </label>
                                    <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>

                <div id="website-settings" className={`${cardClass} lg:col-span-2`}>
                    <h2 className="mb-3 font-semibold">Website Settings (Manage Pages)</h2>
                    <p className="mb-3 text-sm text-slate-500">
                        Imported structure is kept as-is; secret-looking fields are dropped on save.
                    </p>
                    <Form action="/admin/website-settings" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <textarea
                                    name="value" required rows={12} className={`${inputClass} font-mono text-xs`}
                                    defaultValue={JSON.stringify(manage_pages ?? {}, null, 2)}
                                />
                                {errors.value && <span className="text-sm text-red-600">{errors.value}</span>}
                                <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </Layout>
    );
}
