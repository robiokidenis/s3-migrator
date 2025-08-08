import React from 'react';

function MigrationResult({ result }) {
  return (
    <div className="space-y-6">
      <div className="bg-green-900/50 border border-green-700 rounded-lg p-4">
        <p className="text-green-400 font-semibold text-lg">{result.message}</p>
      </div>

      <div className="grid grid-cols-3 gap-4">
        <div className="bg-gray-800 rounded-lg p-6 text-center">
          <p className="text-4xl font-bold text-blue-400">{result.totalFiles}</p>
          <p className="text-sm text-gray-400 mt-2">Total Files</p>
        </div>
        <div className="bg-gray-800 rounded-lg p-6 text-center">
          <p className="text-4xl font-bold text-green-400">{result.successfulFiles}</p>
          <p className="text-sm text-gray-400 mt-2">Successful</p>
        </div>
        <div className="bg-gray-800 rounded-lg p-6 text-center">
          <p className="text-4xl font-bold text-red-400">{result.failedFiles}</p>
          <p className="text-sm text-gray-400 mt-2">Failed</p>
        </div>
      </div>

      {result.errors && result.errors.length > 0 && (
        <div className="bg-gray-800 rounded-lg p-6">
          <h3 className="text-lg font-semibold text-gray-200 mb-4">Error Details</h3>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-gray-900">
                <tr>
                  <th className="px-4 py-3 text-left text-gray-400 font-medium">Object Key</th>
                  <th className="px-4 py-3 text-left text-gray-400 font-medium">Error Message</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-700">
                {result.errors.map((err, index) => (
                  <tr key={index} className="hover:bg-gray-700/50">
                    <td className="px-4 py-3 text-gray-300 font-mono text-xs">
                      {err.objectKey}
                    </td>
                    <td className="px-4 py-3 text-red-400 text-xs">
                      {err.error}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}

export default MigrationResult;