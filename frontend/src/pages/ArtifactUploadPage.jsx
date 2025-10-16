import { useNavigate } from 'react-router-dom';
import Layout from '../components/common/Layout';
import ArtifactUpload from '../components/artifacts/ArtifactUpload';

const ArtifactUploadPage = () => {
  const navigate = useNavigate();

  const handleSuccess = (artifact) => {
    navigate(`/artifacts/${artifact.id}`);
  };

  const handleCancel = () => {
    navigate('/artifacts');
  };

  return (
    <Layout>
      <div className="container mx-auto px-4 py-8">
        <ArtifactUpload onSuccess={handleSuccess} onCancel={handleCancel} />
      </div>
    </Layout>
  );
};

export default ArtifactUploadPage;
