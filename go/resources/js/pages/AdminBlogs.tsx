import { WebsiteList } from '../components/WebsiteAdmin';
import type { ComponentProps } from 'react';

export default function AdminBlogs(props: ComponentProps<typeof WebsiteList>) {
    return <WebsiteList {...props} />;
}
