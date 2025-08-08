import React, { useState } from 'react';
import axios from 'axios';

function ConfigPanel({ title, config, onChange, onConnect, isConnected, loading, hideConnect, showTest }) {
  const [testResult, setTestResult] = useState(null);
  const [testing, setTesting] = useState(false);
  const handleInputChange = (e) => {
    const { name, value } = e.target;
    onChange(prev => ({
      ...prev,
      [name]: value
    }));
    setTestResult(null);
  };

  const handleTestConnection = async () => {
    if (!config.endpoint || !config.accessKeyId || !config.secretAccessKey || !config.bucketName) {
      return;
    }

    setTesting(true);
    setTestResult(null);

    try {
      const response = await axios.post('/test-bucket', {
        endpoint: config.endpoint,
        accessKeyId: config.accessKeyId,
        secretAccessKey: config.secretAccessKey,
        bucketName: config.bucketName,
        region: config.region || 'us-east-1'
      });
      setTestResult(response.data);
    } catch (err) {
      setTestResult({
        success: false,
        message: `Connection failed: ${err.response?.data || err.message}`,
        bucketName: config.bucketName,
        canRead: false,
        canWrite: false,
        objectCount: 0
      });
    } finally {
      setTesting(false);
    }
  };

  return (
    <div className="bg-gray-800 rounded-lg p-6">
      <h3 className="text-xl font-semibold text-gray-200 mb-4">{title}</h3>
      
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-gray-400 mb-2">
            S3 Endpoint URL *
          </label>
          <input
            type="text"
            name="endpoint"
            value={config.endpoint}
            onChange={handleInputChange}
            placeholder="https://s3.amazonaws.com"
            className="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-md text-gray-200 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-400 mb-2">
            Region
          </label>
          <input
            type="text"
            name="region"
            value={config.region}
            onChange={handleInputChange}
            placeholder="us-east-1"
            className="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-md text-gray-200 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-400 mb-2">
            Access Key ID *
          </label>
          <input
            type="text"
            name="accessKeyId"
            value={config.accessKeyId}
            onChange={handleInputChange}
            className="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-md text-gray-200 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-400 mb-2">
            Secret Access Key *
          </label>
          <input
            type="password"
            name="secretAccessKey"
            value={config.secretAccessKey}
            onChange={handleInputChange}
            className="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-md text-gray-200 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
        </div>

        <div className={hideConnect ? 'col-span-2' : ''}>
          <label className="block text-sm font-medium text-gray-400 mb-2">
            Bucket Name *
          </label>
          <input
            type="text"
            name="bucketName"
            value={config.bucketName}
            onChange={handleInputChange}
            className="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-md text-gray-200 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
        </div>

        {!hideConnect && (
          <div className="flex items-end">
            <button
              onClick={onConnect}
              disabled={loading || !config.endpoint || !config.accessKeyId || !config.secretAccessKey || !config.bucketName}
              className={`w-full px-4 py-2 font-medium rounded-md transition-colors ${
                loading || !config.endpoint || !config.accessKeyId || !config.secretAccessKey || !config.bucketName
                  ? 'bg-gray-700 text-gray-500 cursor-not-allowed'
                  : isConnected
                  ? 'bg-green-600 text-white hover:bg-green-700'
                  : 'bg-blue-600 text-white hover:bg-blue-700'
              }`}
            >
              {loading ? 'Connecting...' : isConnected ? 'Connected ✓' : 'Connect'}
            </button>
          </div>
        )}

        {showTest && (
          <div className="flex items-end">
            <button
              onClick={handleTestConnection}
              disabled={testing || !config.endpoint || !config.accessKeyId || !config.secretAccessKey || !config.bucketName}
              className={`w-full px-4 py-2 font-medium rounded-md transition-colors ${
                testing || !config.endpoint || !config.accessKeyId || !config.secretAccessKey || !config.bucketName
                  ? 'bg-gray-700 text-gray-500 cursor-not-allowed'
                  : 'bg-purple-600 text-white hover:bg-purple-700'
              }`}
            >
              {testing ? 'Testing...' : 'Test Connection'}
            </button>
          </div>
        )}
      </div>

      {/* Test Result */}
      {testResult && (
        <div className="mt-4">
          <div className={`p-4 rounded-lg border ${
            testResult.success 
              ? testResult.canRead && testResult.canWrite
                ? 'bg-green-900/50 border-green-700'
                : 'bg-yellow-900/50 border-yellow-700'
              : 'bg-red-900/50 border-red-700'
          }`}>
            <p className={`text-sm font-medium ${
              testResult.success 
                ? testResult.canRead && testResult.canWrite 
                  ? 'text-green-400' 
                  : 'text-yellow-400'
                : 'text-red-400'
            }`}>
              {testResult.message}
            </p>
            
            {testResult.success && (
              <div className="mt-2 grid grid-cols-3 gap-2 text-xs">
                <div className="text-center">
                  <div className={`font-semibold ${testResult.canRead ? 'text-green-400' : 'text-red-400'}`}>
                    {testResult.canRead ? '✓' : '✗'}
                  </div>
                  <div className="text-gray-400">Read</div>
                </div>
                <div className="text-center">
                  <div className={`font-semibold ${testResult.canWrite ? 'text-green-400' : 'text-red-400'}`}>
                    {testResult.canWrite ? '✓' : '✗'}
                  </div>
                  <div className="text-gray-400">Write</div>
                </div>
                <div className="text-center">
                  <div className="font-semibold text-blue-400">{testResult.objectCount}</div>
                  <div className="text-gray-400">Objects</div>
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

export default ConfigPanel;