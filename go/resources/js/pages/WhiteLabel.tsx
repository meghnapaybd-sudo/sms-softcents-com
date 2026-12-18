import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';

interface Props {
    white_label_title?: string | null;
    white_label_logo?: string | null;
    white_label_phone?: string | null;
    white_label_email?: string | null;
    white_label_footer?: string | null;
    custom_domain?: string | null;
}

export default function WhiteLabel(props: Props) {
    return (
        <Layout title="White Label Settings">
            <div className={`${cardClass} max-w-xl`}>
                <Form action="/reseller/white-label" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="white_label_title" defaultValue={props.white_label_title ?? ''} placeholder="Brand title" className={inputClass} />
                            <input name="white_label_logo" defaultValue={props.white_label_logo ?? ''} placeholder="Logo URL" className={inputClass} />
                            <input name="white_label_phone" defaultValue={props.white_label_phone ?? ''} placeholder="Phone" className={inputClass} />
                            <input name="white_label_email" type="email" defaultValue={props.white_label_email ?? ''} placeholder="Email" className={inputClass} />
                            {errors.white_label_email && <span className="text-sm text-red-600">{errors.white_label_email}</span>}
                            <input name="custom_domain" defaultValue={props.custom_domain ?? ''} placeholder="Custom domain (sms.example.com)" className={inputClass} />
                            {errors.custom_domain && <span className="text-sm text-red-600">{errors.custom_domain}</span>}
                            <textarea name="white_label_footer" defaultValue={props.white_label_footer ?? ''} placeholder="Footer text" className={inputClass} rows={3} />
                            <button type="submit" disabled={processing} className={buttonClass}>Save করুন</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
