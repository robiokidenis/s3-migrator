import React, { useState } from 'react';

function FileTree({ node }) {
  const [expanded, setExpanded] = useState(true);

  const formatSize = (bytes) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const toggleExpanded = () => {
    if (node.isFolder) {
      setExpanded(!expanded);
    }
  };

  return (
    <div className="select-none">
      <div
        className={`flex items-center py-1 px-2 hover:bg-gray-700 rounded cursor-pointer ${
          node.isFolder ? '' : 'ml-4'
        }`}
        onClick={toggleExpanded}
      >
        {node.isFolder && (
          <span className="mr-2 text-gray-400">
            {expanded ? '▼' : '▶'}
          </span>
        )}
        <span className="mr-2">
          {node.isFolder ? '📁' : '📄'}
        </span>
        <span className="flex-1 text-sm text-gray-200">
          {node.name}
        </span>
        {!node.isFolder && (
          <span className="text-xs text-gray-500">
            {formatSize(node.size)}
          </span>
        )}
      </div>
      {node.isFolder && expanded && node.children && (
        <div className="ml-4">
          {node.children.map((child, index) => (
            <FileTree key={`${child.path}-${index}`} node={child} />
          ))}
        </div>
      )}
    </div>
  );
}

export default FileTree;