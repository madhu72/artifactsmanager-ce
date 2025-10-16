import { useNavigate } from 'react-router-dom';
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
    <div className="container mx-auto px-4 py-8">
      <ArtifactUpload onSuccess={handleSuccess} onCancel={handleCancel} />
    </div>
  );
};

export default ArtifactUploadPage;
