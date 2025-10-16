import React from 'react';
import { useAuth } from '../context/AuthContext';
import { useNavigate } from 'react-router-dom';
import Layout from '../components/common/Layout';

const Dashboard = () => {
  const { user } = useAuth();
  const navigate = useNavigate();

  return (
    <Layout>
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="card">
          <h2 className="text-xl font-semibold mb-4">Dashboard</h2>
          <p className="text-gray-600 mb-6">
            Welcome to your Artifact Manager dashboard. Manage your digital artifacts with blockchain-based version control and secure sharing.
          </p>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <button
              onClick={() => navigate('/artifacts')}
              className="bg-blue-50 p-6 rounded-lg hover:bg-blue-100 transition-colors text-left"
            >
              <h3 className="font-semibold text-lg mb-2">Artifacts</h3>
              <p className="text-gray-600 text-sm">
                Manage your digital artifacts with blockchain-based version control.
              </p>
              <p className="text-xs text-blue-600 font-medium mt-2">View Artifacts →</p>
            </button>

            <button
              onClick={() => navigate('/artifacts/new')}
              className="bg-green-50 p-6 rounded-lg hover:bg-green-100 transition-colors text-left"
            >
              <h3 className="font-semibold text-lg mb-2">Upload</h3>
              <p className="text-gray-600 text-sm">
                Upload new artifacts and create genesis blocks on the blockchain.
              </p>
              <p className="text-xs text-green-600 font-medium mt-2">Upload Now →</p>
            </button>

            <button
              onClick={() => navigate('/shared')}
              className="bg-purple-50 p-6 rounded-lg hover:bg-purple-100 transition-colors text-left"
            >
              <h3 className="font-semibold text-lg mb-2">Shared with Me</h3>
              <p className="text-gray-600 text-sm">
                View artifacts that others have shared with you.
              </p>
              <p className="text-xs text-purple-600 font-medium mt-2">View Shared →</p>
            </button>

            <button
              onClick={() => navigate('/groups')}
              className="bg-indigo-50 p-6 rounded-lg hover:bg-indigo-100 transition-colors text-left"
            >
              <h3 className="font-semibold text-lg mb-2">Groups</h3>
              <p className="text-gray-600 text-sm">
                Manage collaboration groups and team members.
              </p>
              <p className="text-xs text-indigo-600 font-medium mt-2">View Groups →</p>
            </button>
          </div>

          <div className="mt-8">
            <h3 className="font-semibold text-lg mb-4">User Profile</h3>
            <div className="bg-gray-50 p-4 rounded-lg space-y-2">
              <p><span className="font-medium">Username:</span> {user?.username}</p>
              <p><span className="font-medium">Email:</span> {user?.email}</p>
              <p><span className="font-medium">Full Name:</span> {user?.profile?.full_name || 'Not set'}</p>
              <p><span className="font-medium">User ID:</span> {user?.id}</p>
            </div>
          </div>
        </div>
      </div>
    </Layout>
  );
};

export default Dashboard;
