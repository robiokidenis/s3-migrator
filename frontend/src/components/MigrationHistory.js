import React, { useState, useEffect } from 'react';
import axios from 'axios';

function MigrationHistory({ onResumeJob }) {
  const [migrations, setMigrations] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    fetchMigrations();
  }, []);

  const fetchMigrations = async () => {
    try {
      setLoading(true);
      const response = await axios.get('/migrations');
      setMigrations(response.data);
    } catch (err) {
      setError(err.response?.data || err.message);
    } finally {
      setLoading(false);
    }
  };

  const handleResumeJob = (job) => {
    if (onResumeJob) {
      onResumeJob(job);
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'running': return 'bg-green-900 text-green-300';
      case 'paused': return 'bg-yellow-900 text-yellow-300';
      case 'completed': return 'bg-blue-900 text-blue-300';
      case 'failed': return 'bg-red-900 text-red-300';
      default: return 'bg-gray-900 text-gray-300';
    }
  };

  const formatDuration = (start, end) => {
    const duration = new Date(end) - new Date(start);
    const minutes = Math.floor(duration / 60000);
    const seconds = Math.floor((duration % 60000) / 1000);
    return `${minutes}m ${seconds}s`;
  };

  if (loading) {
    return (
      <div className="bg-gray-800 rounded-lg p-6">
        <div className="flex items-center justify-center">
          <div className="text-gray-400">Loading migration history...</div>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-gray-800 rounded-lg p-6">
        <div className="text-red-400">Error loading migrations: {error}</div>
      </div>
    );
  }

  return (
    <div className="bg-gray-800 rounded-lg p-6">
      <div className="flex justify-between items-center mb-4">
        <h3 className="text-lg font-semibold text-gray-200">Migration History</h3>
        <button
          onClick={fetchMigrations}
          className="text-sm text-blue-400 hover:text-blue-300"
        >
          🔄 Refresh
        </button>
      </div>

      {migrations.length === 0 ? (
        <div className="text-center text-gray-500 py-8">
          No migrations found
        </div>
      ) : (
        <div className="space-y-3">
          {migrations
            .sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt))
            .map((job) => (
              <div
                key={job.id}
                className="bg-gray-900 rounded-lg p-4 border border-gray-700 hover:border-gray-600 transition-colors"
              >
                <div className="flex justify-between items-start mb-3">
                  <div className="flex-1">
                    <div className="flex items-center space-x-3">
                      <span className={`px-2 py-1 rounded-full text-xs font-medium ${getStatusColor(job.status)}`}>
                        {job.status.toUpperCase()}
                      </span>
                      <span className="text-sm text-gray-400">ID: {job.id}</span>
                    </div>
                    <div className="mt-2 text-sm text-gray-300">
                      <div>
                        {job.sourceConfig.sourceBucket} → {job.sourceConfig.destBucket}
                      </div>
                      <div className="text-xs text-gray-500 mt-1">
                        {job.sourceConfig.sourceEndpoint} → {job.sourceConfig.destEndpoint}
                      </div>
                    </div>
                  </div>
                  
                  {(job.status === 'paused' || job.status === 'failed') && (
                    <button
                      onClick={() => handleResumeJob(job)}
                      className="px-3 py-1 text-xs bg-green-600 text-white rounded hover:bg-green-700 transition-colors"
                    >
                      Resume
                    </button>
                  )}
                </div>

                {/* Progress Bar */}
                <div className="mb-3">
                  <div className="flex justify-between text-xs text-gray-500 mb-1">
                    <span>{Math.round(job.progressPercent)}% complete</span>
                    <span>{job.completedFiles + job.failedFiles} / {job.totalFiles}</span>
                  </div>
                  <div className="w-full bg-gray-700 rounded-full h-2">
                    <div
                      className={`h-2 rounded-full transition-all ${
                        job.status === 'completed' ? 'bg-green-500' : 
                        job.status === 'failed' ? 'bg-red-500' : 'bg-blue-500'
                      }`}
                      style={{ width: `${job.progressPercent}%` }}
                    />
                  </div>
                </div>

                {/* Statistics */}
                <div className="grid grid-cols-3 gap-4 text-center text-xs">
                  <div>
                    <div className="font-semibold text-green-400">{job.completedFiles}</div>
                    <div className="text-gray-500">Completed</div>
                  </div>
                  <div>
                    <div className="font-semibold text-red-400">{job.failedFiles}</div>
                    <div className="text-gray-500">Failed</div>
                  </div>
                  <div>
                    <div className="font-semibold text-blue-400">
                      {job.status === 'completed' ? formatDuration(job.createdAt, job.updatedAt) : '—'}
                    </div>
                    <div className="text-gray-500">Duration</div>
                  </div>
                </div>

                {/* Timestamps */}
                <div className="flex justify-between text-xs text-gray-500 mt-3 pt-3 border-t border-gray-700">
                  <span>Started: {new Date(job.createdAt).toLocaleString()}</span>
                  <span>Updated: {new Date(job.updatedAt).toLocaleString()}</span>
                </div>

                {/* Errors Summary */}
                {job.errors && job.errors.length > 0 && (
                  <div className="mt-2 text-xs text-red-400">
                    ⚠ {job.errors.length} error(s) encountered
                  </div>
                )}
              </div>
            ))}
        </div>
      )}
    </div>
  );
}

export default MigrationHistory;