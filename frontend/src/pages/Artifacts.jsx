import Layout from '../components/common/Layout';
import ArtifactList from '../components/artifacts/ArtifactList';

const Artifacts = () => {
  return (
    <Layout>
      <div className="container mx-auto px-4 py-8">
        <ArtifactList />
      </div>
    </Layout>
  );
};

export default Artifacts;
