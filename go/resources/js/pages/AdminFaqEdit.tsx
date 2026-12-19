import { WebsiteEdit } from '../components/WebsiteAdmin';
import type { ComponentProps } from 'react';

export default function AdminFaqEdit(props: ComponentProps<typeof WebsiteEdit>) {
    return <WebsiteEdit {...props} />;
}
