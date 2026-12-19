import { WebsiteCreate } from '../components/WebsiteAdmin';
import type { ComponentProps } from 'react';

export default function AdminFaqCreate(props: ComponentProps<typeof WebsiteCreate>) {
    return <WebsiteCreate {...props} />;
}
