import { WebsiteList } from '../components/WebsiteAdmin';
import type { ComponentProps } from 'react';

export default function AdminFaqs(props: ComponentProps<typeof WebsiteList>) {
    return <WebsiteList {...props} />;
}
