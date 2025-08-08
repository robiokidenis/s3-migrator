import React, { useState, useEffect } from 'react';
import axios from 'axios';

function MigrationProgress({ job, onComplete }) {
  const [currentJob, setCurrentJob] = useState(job);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let intervalId;
    
    if (currentJob && (currentJob.status === 'running' || currentJob.status === 'paused')) {
      intervalId = setInterval(async () => {
        try {
          const response = await axios.get(`/migration/${currentJob.id}/status`);
          setCurrentJob(response.data.job);
          
          if (response.data.job.status === 'completed' || response.data.job.status === 'failed') {
            if (onComplete) onComplete(response.data.job);
          }
        } catch (err) {
          console.error('Failed to fetch job status:', err);
        }
      }, 2000); // Poll every 2 seconds
    }

    return () => {
      if (intervalId) clearInterval(intervalId);
    };
  }, [currentJob?.id, currentJob?.status, onComplete]);

  const handlePause = async () => {
    if (!currentJob) return;
    
    setLoading(true);
    try {
      const response = await axios.post(`/migration/${currentJob.id}/pause`);
      setCurrentJob(response.data.job);
    } catch (err) {
      console.error('Failed to pause migration:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleResume = async () => {
    if (!currentJob) return;
    
    setLoading(true);
    try {
      const response = await axios.post(`/migration/${currentJob.id}/resume`);
      setCurrentJob(response.data.job);
    } catch (err) {
      console.error('Failed to resume migration:', err);
    } finally {
      setLoading(false);
    }
  };

  if (!currentJob) return null;

  const getStatusColor = (status) => {
    switch (status) {
      case 'running': return 'text-green-400';
      case 'paused': return 'text-yellow-400';
      case 'completed': return 'text-blue-400';
      case 'failed': return 'text-red-400';
      default: return 'text-gray-400';
    }
  };

  const getStatusIcon = (status) => {
    switch (status) {
      case 'running': return '▶';
      case 'paused': return '⏸';
      case 'completed': return '✓';
      case 'failed': return '✗';
      default: return '●';
    }
  };

  return (
    <div className="bg-gray-800 rounded-lg p-6 space-y-4">
      <div className="flex justify-between items-center">
        <h3 className="text-lg font-semibold text-gray-200">Migration Progress</h3>
        <div className="flex items-center space-x-2">
          <span className={`text-sm font-medium ${getStatusColor(currentJob.status)}`}>
            {getStatusIcon(currentJob.status)} {currentJob.status.toUpperCase()}
          </span>
          <span className="text-xs text-gray-500">ID: {currentJob.id}</span>
        </div>
      </div>

      {/* Progress Bar */}
      <div className="space-y-2">
        <div className="flex justify-between text-sm text-gray-400">
          <span>Progress: {Math.round(currentJob.progressPercent)}%</span>
          <span>
            {currentJob.completedFiles + currentJob.failedFiles} / {currentJob.totalFiles} files
          </span>
        </div>
        <div className="w-full bg-gray-700 rounded-full h-3">
          <div
            className="bg-blue-500 h-3 rounded-full transition-all duration-300"
            style={{ width: `${currentJob.progressPercent}%` }}
          />
        </div>
      </div>

      {/* Statistics */}
      <div className="grid grid-cols-3 gap-4">
        <div className="text-center">
          <div className="text-2xl font-bold text-blue-400">{currentJob.totalFiles}</div>
          <div className="text-xs text-gray-500">Total</div>
        </div>
        <div className="text-center">
          <div className="text-2xl font-bold text-green-400">{currentJob.completedFiles}</div>
          <div className="text-xs text-gray-500">Completed</div>
        </div>
        <div className="text-center">
          <div className="text-2xl font-bold text-red-400">{currentJob.failedFiles}</div>
          <div className="text-xs text-gray-500">Failed</div>
        </div>
      </div>

      {/* Controls */}
      {(currentJob.status === 'running' || currentJob.status === 'paused') && (
        <div className="flex justify-center space-x-4">
          {currentJob.status === 'running' ? (
            <button
              onClick={handlePause}
              disabled={loading}
              className="px-4 py-2 bg-yellow-600 text-white rounded-md hover:bg-yellow-700 disabled:opacity-50 transition-colors"
            >
              {loading ? 'Pausing...' : '⏸ Pause'}
            </button>
          ) : (
            <button
              onClick={handleResume}
              disabled={loading}
              className="px-4 py-2 bg-green-600 text-white rounded-md hover:bg-green-700 disabled:opacity-50 transition-colors"
            >
              {loading ? 'Resuming...' : '▶ Resume'}
            </button>
          )}
        </div>
      )}

      {/* Time Info */}
      <div className="flex justify-between text-xs text-gray-500">
        <span>Started: {new Date(currentJob.createdAt).toLocaleString()}</span>
        <span>Updated: {new Date(currentJob.updatedAt).toLocaleString()}</span>
      </div>

      {/* Recent Errors */}
      {currentJob.errors && currentJob.errors.length > 0 && (
        <details className="mt-4">
          <summary className="text-sm text-red-400 cursor-pointer hover:text-red-300">
            Recent Errors ({currentJob.errors.length})
          </summary>
          <div className="mt-2 max-h-32 overflow-y-auto space-y-1">
            {currentJob.errors.slice(-5).map((error, index) => (
              <div key={index} className="text-xs text-red-300 bg-red-900/20 p-2 rounded">
                <span className="font-mono">{error.objectKey}</span>: {error.error}
              </div>
            ))}
          </div>
        </details>
      )}
    </div>
  );
}

export default MigrationProgress;