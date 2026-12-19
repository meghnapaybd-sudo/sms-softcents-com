import { Link } from '@inertiajs/react';
import { buttonClass, cardClass } from '../components/Layout';
import WebLayout from '../components/WebLayout';
import type { Paginator, Rates, SmsPackage } from '../types';
import { taka } from '../types';

interface CMSItem { id: number; title: string; body?: string | null; excerpt?: string | null; image?: string | null }
interface Props {
    packages: Paginator<SmsPackage>;
    rates: Rates;
    page_data?: Record<string, any> | null;
    services?: CMSItem[];
    faqs?: CMSItem[];
    testimonials?: CMSItem[];
}

const img = (p?: string | null) => (p ? (p.startsWith('http') || p.startsWith('/') ? p : `/${p}`) : null);

// Old PHP homepage (web/index.blade.php): banner with typer words,
// feature strip, contact features, real-time delivery access,
// services, FAQs, pricing plans, testimonials — content from the
// manage-pages option + CMS, exactly as the old panel stored it.
export default function Home({ packages, page_data, services = [], faqs = [], testimonials = [] }: Props) {
    const h = (page_data?.headings ?? {}) as Record<string, any>;
    const sliderTitle = h.slider_title || 'Bulk SMS Marketing Software For';
    const typer: string[] = Array.isArray(h.sms_pro_text) ? h.sms_pro_text : ['Retailer', 'Wholesaler', 'API Saler'];
    const featureTitles: string[] = h.feature_section_title ?? ['1100+', '24x7 Support', 'Reliable Delivery', 'API Access'];
    const featureDes: string[] = h.feature_section_short_des ?? ['Happy Customers', 'Customer can get help', 'Confidently deliver your SMS', 'We are giving free API'];
    const featureLogos: (string | null)[] = page_data?.feature_section_logo ?? [];
    const contactTitles: string[] = h.contact_section_title ?? ['SMS Service', 'Enhances Communication', 'Time Efficient'];
    const contactDes: string[] = h.contact_section_short_des ?? [];
    const contactLogos: (string | null)[] = page_data?.contact_section_logo ?? [];

    return (
        <WebLayout title="SoftCents SMS — Bulk SMS Platform">
            {/* banner-section */}
            <section className="mb-10 grid items-center gap-8 rounded-lg bg-white p-6 shadow-sm sm:p-10 lg:grid-cols-2">
                <div>
                    <h1 className="text-3xl font-bold leading-tight sm:text-4xl">
                        {sliderTitle} <span className="text-[#4876FF]">{typer[0]}</span>
                    </h1>
                    {typer.length > 1 && <p className="mt-2 text-sm text-slate-500">{typer.join(' • ')}</p>}
                    <p className="mt-4 max-w-xl text-slate-700">{h.slider_description || 'Make your global bulk message delivery faster & more reliable. We will take care of all the complexities for you.'}</p>
                    <div className="mt-6 flex flex-wrap items-center gap-4">
                        <a href={h.slider_btn1_link || '#pricing'} className={buttonClass}>{h.slider_btn1 || 'Buy Now'} →</a>
                        <span className="inline-flex items-center gap-2 text-sm font-medium">
                            <span className="flex h-10 w-10 items-center justify-center rounded-full bg-[#4876FF] text-white">▶</span>
                            {h.slider_btn2 || 'Watch Video'}
                        </span>
                    </div>
                </div>
                {img(page_data?.slider_image) && (
                    <div className="hidden md:block">
                        <img src={img(page_data?.slider_image)!} alt="banner-img" className="mx-auto max-h-96 w-auto" />
                    </div>
                )}
            </section>

            {/* envato-section */}
            <section className="mb-10 grid gap-6 rounded-lg bg-white p-6 shadow-sm sm:grid-cols-2 xl:grid-cols-4">
                {featureTitles.map((title, i) => (
                    <div key={i} className="flex gap-3">
                        {img(featureLogos[i]) && <img src={img(featureLogos[i])!} alt={title} className="h-12 w-12 shrink-0 object-contain" />}
                        <div>
                            <h4 className="font-bold">{title}</h4>
                            <p className="text-sm text-slate-600">{featureDes[i] ?? ''}</p>
                        </div>
                    </div>
                ))}
            </section>

            {/* our-feature-section */}
            <section className="mb-10" id="feature">
                <div className="mb-6 text-center">
                    <h2 className="text-2xl font-bold">{h.contact_title || 'Connect with your customers around the globe.'}</h2>
                    {h.contact_description && <p className="mx-auto mt-2 max-w-2xl text-sm text-slate-600">{h.contact_description}</p>}
                </div>
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {contactTitles.map((title, i) => (
                        <div key={i} className={cardClass}>
                            {img(contactLogos[i]) && <img src={img(contactLogos[i])!} alt={title} className="mb-3 h-14 w-14 object-contain" />}
                            <h3 className="mb-1 font-semibold">{title}</h3>
                            <p className="text-sm text-slate-600">{contactDes[i] ?? ''}</p>
                        </div>
                    ))}
                </div>
            </section>

            {/* service-provide-section */}
            <section className="mb-10 grid items-center gap-8 rounded-lg bg-white p-6 shadow-sm sm:p-10 lg:grid-cols-2">
                {img(page_data?.access_section_image) && <img src={img(page_data?.access_section_image)!} alt="" className="mx-auto max-h-80 w-auto" />}
                <div>
                    <h2 className="text-2xl font-bold">{h['access-section_title'] || 'Access Real-Time Delivery'}</h2>
                    <p className="mt-3 text-sm text-slate-600">{h['access-section_short_des'] ?? ''}</p>
                    <p className="mt-2 text-sm text-slate-600">{h['access-section_description'] ?? ''}</p>
                    <a href={h['access-section_btn_link'] || '#pricing'} className={`${buttonClass} mt-5`}>
                        {h['access-section_btn'] || "Let's Give a Try"} →
                    </a>
                </div>
            </section>

            {/* premium-product-section */}
            {services.length > 0 && (
                <section className="mb-10" id="services">
                    <h2 className="mb-6 text-center text-2xl font-bold">{h.service_title || 'Services We Provide'}</h2>
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {services.map((s) => (
                            <div key={s.id} className={cardClass}>
                                {img(s.image) && <img src={img(s.image)!} alt={s.title} className="mb-3 h-14 w-14 object-contain" />}
                                <h3 className="mb-1 font-semibold">{s.title}</h3>
                                <p className="text-sm text-slate-600">{(s.excerpt || s.body || '').slice(0, 150)}</p>
                            </div>
                        ))}
                    </div>
                </section>
            )}

            {/* faqs-section */}
            {faqs.length > 0 && (
                <section className="mb-10" id="faqs">
                    <h2 className="mb-6 text-center text-2xl font-bold">{h.faqs_title || 'Frequently Asked Questions'}</h2>
                    <div className="grid items-start gap-8 lg:grid-cols-2">
                        <div className="space-y-3">
                            {faqs.map((f) => (
                                <details key={f.id} className="rounded-lg border border-slate-200 bg-white p-4 shadow-sm">
                                    <summary className="cursor-pointer font-semibold">{f.title}</summary>
                                    <p className="mt-2 text-sm text-slate-600">{f.body}</p>
                                </details>
                            ))}
                        </div>
                        {img(page_data?.faqs_image) && <img src={img(page_data?.faqs_image)!} alt="" className="mx-auto max-h-80 w-auto" />}
                    </div>
                </section>
            )}

            {/* pricing-section */}
            <section className="mb-10" id="pricing">
                <h2 className="mb-6 text-center text-2xl font-bold">{h.pricing_title || 'Our Pricing Plan'}</h2>
                <PackageGrid packages={packages.data} />
            </section>

            {/* testimonial-section */}
            {testimonials.length > 0 && (
                <section className="mb-10">
                    <div className="mb-6 text-center">
                        <h2 className="text-2xl font-bold">{h.client_title || 'What Our Client Say'}</h2>
                        {h.client_description && <p className="mx-auto mt-2 max-w-2xl text-sm text-slate-600">{h.client_description}</p>}
                    </div>
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {testimonials.map((t) => (
                            <div key={t.id} className={cardClass}>
                                {img(t.image) && <img src={img(t.image)!} alt={t.title} className="mb-3 h-14 w-14 rounded-full object-cover" />}
                                <p className="text-sm text-slate-600">{t.body || t.excerpt}</p>
                                <h3 className="mt-3 font-semibold">{t.title}</h3>
                            </div>
                        ))}
                    </div>
                </section>
            )}
        </WebLayout>
    );
}

export function PackageGrid({ packages, priceDisplays }: { packages: SmsPackage[]; priceDisplays?: Record<string, string> }) {
    if (packages.length === 0) {
        return <p className="text-sm text-slate-600">No packages have been published yet.</p>;
    }
    return (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {packages.map((pkg) => (
                <div key={pkg.id} className={cardClass}>
                    <h3 className="font-semibold break-words">{pkg.name}</h3>
                    <p className="mt-2 text-2xl font-bold">{priceDisplays?.[pkg.id] ?? taka(pkg.price_paisa)}</p>
                    <ul className="mt-3 space-y-1 text-sm text-slate-600">
                        <li>Balance credit: {taka(pkg.balance_credit_paisa)}</li>
                        <li>Masking rate: {taka(pkg.masking_rate_paisa)}/segment</li>
                        <li>Non-masking rate: {taka(pkg.non_masking_rate_paisa)}/segment</li>
                        <li>Validity: {pkg.validity_days} days</li>
                    </ul>
                    <Link href="/register" className={`${buttonClass} mt-4 w-full sm:w-auto`}>
                        Buy Package
                    </Link>
                </div>
            ))}
        </div>
    );
}
