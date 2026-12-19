import Layout from '../components/Layout';
import ClientSecretCard from '../components/ClientSecretCard';

interface Props {
    client_id: string;
    allow_api: boolean;
    has_secret: boolean;
}

// Old PHP "Api Key & Secret" page.
export default function DeveloperOptions({ client_id, has_secret }: Props) {
    return (
        <Layout title="API Key">
            <ClientSecretCard client_id={client_id} has_secret={has_secret} />
        </Layout>
    );
}
