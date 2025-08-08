import React, { useState } from 'react';
import axios from 'axios';
import FileTree from './components/FileTree';
import ConfigPanel from './components/ConfigPanel';
import MigrationResult from './components/MigrationResult';
import MigrationProgress from './components/MigrationProgress';
import MigrationHistory from './components/MigrationHistory';

function App() {
  const [sourceConfig, setSourceConfig] = useState({
    endpoint: '',
    accessKeyId: '',
    secretAccessKey: '',
    bucketName: '',
    region: ''
  });

  const [destConfig, setDestConfig] = useState({
    endpoint: '',
    accessKeyId: '',
    secretAccessKey: '',
    bucketName: '',
    region: ''
  });

  const [fileTree, setFileTree] = useState(null);
  const [loading, setLoading] = useState(false);
  const [currentJob, setCurrentJob] = useState(null);
  const [result, setResult] = useState(null);
  const [error, setError] = useState(null);
  const [activeTab, setActiveTab] = useState('config');

  const handleSourceConnect = async () => {
    setLoading(true);
    setError(null);
    setFileTree(null);

    try {
      const response = await axios.post('/list-bucket', {
        endpoint: sourceConfig.endpoint,
        accessKeyId: sourceConfig.accessKeyId,
        secretAccessKey: sourceConfig.secretAccessKey,
        bucketName: sourceConfig.bucketName,
        region: sourceConfig.region
      });
      setFileTree(response.data);
    } catch (err) {
      setError(`Failed to connect to source bucket: ${err.response?.data || err.message}`);
    } finally {
      setLoading(false);
    }
  };

  const handleMigration = async (resumeJobId = null) => {
    if (!fileTree) {
      setError('Please connect to source bucket first');
      return;
    }

    setError(null);
    setResult(null);
    setCurrentJob(null);
    setActiveTab('progress');

    try {
      const response = await axios.post('/migrate', {
        sourceEndpoint: sourceConfig.endpoint,
        sourceAccessKeyId: sourceConfig.accessKeyId,
        sourceSecretAccessKey: sourceConfig.secretAccessKey,
        sourceBucket: sourceConfig.bucketName,
        sourceRegion: sourceConfig.region,
        destEndpoint: destConfig.endpoint,
        destAccessKeyId: destConfig.accessKeyId,
        destSecretAccessKey: destConfig.secretAccessKey,
        destBucket: destConfig.bucketName,
        destRegion: destConfig.region,
        resumeJobId: resumeJobId
      });
      setCurrentJob(response.data.job);
    } catch (err) {
      setError(`Migration failed: ${err.response?.data || err.message}`);
      setActiveTab('config');
    }
  };

  const handleJobComplete = (completedJob) => {
    setCurrentJob(completedJob);
    setResult({
      totalFiles: completedJob.totalFiles,
      successfulFiles: completedJob.completedFiles,
      failedFiles: completedJob.failedFiles,
      errors: completedJob.errors,
      message: `Migration ${completedJob.status}: ${completedJob.completedFiles} successful, ${completedJob.failedFiles} failed out of ${completedJob.totalFiles} total files`
    });
    setActiveTab('result');
  };

  const handleResumeJob = (job) => {
    handleMigration(job.id);
  };

  const handleTestConfig = () => {
    // Example configuration for testing
    setSourceConfig({
      endpoint: 'https://s3.amazonaws.com',
      accessKeyId: 'YOUR_ACCESS_KEY_ID',
      secretAccessKey: 'YOUR_SECRET_ACCESS_KEY',
      bucketName: 'your-source-bucket',
      region: 'us-east-1'
    });
  };

  return (
    <div className="min-h-screen bg-gray-900 text-gray-100">
      <header className="bg-gray-800 border-b border-gray-700">
        <div className="px-6 py-4">
          <div className="flex items-center justify-between">
            <h1 className="text-2xl font-bold text-blue-400">S3 Bucket Migration Tool</h1>
            <button
              onClick={handleTestConfig}
              className="px-4 py-2 text-sm bg-gray-700 hover:bg-gray-600 rounded-md transition-colors"
            >
              Load Example Config
            </button>
          </div>
        </div>
      </header>

      <div className="flex h-[calc(100vh-73px)]">
        {/* Left Panel - File Tree */}
        <div className="w-1/3 bg-gray-800 border-r border-gray-700 overflow-hidden flex flex-col">
          <div className="px-4 py-3 bg-gray-900 border-b border-gray-700">
            <h2 className="text-lg font-semibold text-gray-200">Source Bucket Contents</h2>
          </div>
          <div className="flex-1 overflow-auto p-4">
            {loading ? (
              <div className="flex items-center justify-center h-full">
                <div className="text-gray-400">Loading bucket contents...</div>
              </div>
            ) : fileTree ? (
              <FileTree node={fileTree} />
            ) : (
              <div className="text-gray-500 text-center mt-8">
                Connect to a source bucket to view contents
              </div>
            )}
          </div>
          {fileTree && (
            <div className="px-4 py-3 bg-gray-900 border-t border-gray-700">
              <div className="text-sm text-gray-400">
                Total files: {countFiles(fileTree)}
              </div>
            </div>
          )}
        </div>

        {/* Right Panel - Configuration */}
        <div className="flex-1 bg-gray-900 overflow-hidden flex flex-col">
          <div className="border-b border-gray-700">
            <div className="flex">
              <button
                onClick={() => setActiveTab('config')}
                className={`px-6 py-3 font-medium transition-colors ${
                  activeTab === 'config'
                    ? 'text-blue-400 border-b-2 border-blue-400'
                    : 'text-gray-400 hover:text-gray-200'
                }`}
              >
                Configuration
              </button>
              <button
                onClick={() => setActiveTab('progress')}
                className={`px-6 py-3 font-medium transition-colors ${
                  activeTab === 'progress'
                    ? 'text-blue-400 border-b-2 border-blue-400'
                    : 'text-gray-400 hover:text-gray-200'
                }`}
              >
                Progress {currentJob && currentJob.status === 'running' && '●'}
              </button>
              <button
                onClick={() => setActiveTab('history')}
                className={`px-6 py-3 font-medium transition-colors ${
                  activeTab === 'history'
                    ? 'text-blue-400 border-b-2 border-blue-400'
                    : 'text-gray-400 hover:text-gray-200'
                }`}
              >
                History
              </button>
              <button
                onClick={() => setActiveTab('result')}
                className={`px-6 py-3 font-medium transition-colors ${
                  activeTab === 'result'
                    ? 'text-blue-400 border-b-2 border-blue-400'
                    : 'text-gray-400 hover:text-gray-200'
                }`}
              >
                Result
              </button>
            </div>
          </div>

          <div className="flex-1 overflow-auto">
            {activeTab === 'config' ? (
              <div className="p-6 space-y-6">
                <ConfigPanel
                  title="Source Bucket Configuration"
                  config={sourceConfig}
                  onChange={setSourceConfig}
                  onConnect={handleSourceConnect}
                  isConnected={!!fileTree}
                  loading={loading}
                />

                <ConfigPanel
                  title="Destination Bucket Configuration"
                  config={destConfig}
                  onChange={setDestConfig}
                  hideConnect
                  showTest
                />

                {error && (
                  <div className="p-4 bg-red-900/50 border border-red-700 rounded-lg">
                    <p className="text-red-400">{error}</p>
                  </div>
                )}

                <div className="flex justify-center pt-4">
                  <button
                    onClick={() => handleMigration()}
                    disabled={!fileTree || !destConfig.endpoint || !destConfig.accessKeyId || !destConfig.secretAccessKey || !destConfig.bucketName}
                    className={`px-8 py-3 font-semibold rounded-lg transition-colors ${
                      !fileTree || !destConfig.endpoint || !destConfig.accessKeyId || !destConfig.secretAccessKey || !destConfig.bucketName
                        ? 'bg-gray-700 text-gray-500 cursor-not-allowed'
                        : 'bg-blue-600 text-white hover:bg-blue-700'
                    }`}
                  >
                    Start Migration
                  </button>
                </div>
              </div>
            ) : activeTab === 'progress' ? (
              <div className="p-6">
                {currentJob ? (
                  <MigrationProgress 
                    job={currentJob} 
                    onComplete={handleJobComplete}
                  />
                ) : (
                  <div className="text-center text-gray-500 py-12">
                    No active migration. Start a migration from the Configuration tab.
                  </div>
                )}
              </div>
            ) : activeTab === 'history' ? (
              <div className="p-6">
                <MigrationHistory onResumeJob={handleResumeJob} />
              </div>
            ) : (
              <div className="p-6">
                {result ? (
                  <MigrationResult result={result} />
                ) : (
                  <div className="text-center text-gray-500 py-12">
                    No migration results yet. Start a migration from the Configuration tab.
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function countFiles(node) {
  if (!node.isFolder) return 1;
  let count = 0;
  if (node.children) {
    for (const child of node.children) {
      if (!child.isFolder) {
        count++;
      } else {
        count += countFiles(child);
      }
    }
  }
  return count;
}

export default App;