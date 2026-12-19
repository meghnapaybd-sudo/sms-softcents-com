import { WebsiteList } from '../components/WebsiteAdmin';
import type { ComponentProps } from 'react';

export default function AdminServices(props: ComponentProps<typeof WebsiteList>) {
    return <WebsiteList {...props} />;
}
