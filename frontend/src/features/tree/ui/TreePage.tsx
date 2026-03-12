import { useState, useEffect, useCallback, type ReactElement } from 'react';
import { api } from '../../../shared/api/client';
import type { TreeNode, TreeResponse } from '../../../shared/api/types';
import './TreePage.css';

interface ExpandedPaths {
  [path: string]: boolean;
}

export function TreePage() {
  const [treeData, setTreeData] = useState<TreeNode[]>([]);
  const [expandedPaths, setExpandedPaths] = useState<ExpandedPaths>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadRoot = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data: TreeResponse = await api.tree.getRoot();
      setTreeData(data.nodes);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load tree');
    } finally {
      setLoading(false);
    }
  }, []);

  const loadChildren = useCallback(async (path: string) => {
    try {
      const data: TreeResponse = await api.tree.getChildren(path);
      return data.nodes;
    } catch (err) {
      console.error('Failed to load children:', err);
      return [];
    }
  }, []);

  useEffect(() => {
    loadRoot();
  }, [loadRoot]);

  const toggleExpand = async (node: TreeNode) => {
    if (node.type !== 'directory') return;

    const newExpanded = { ...expandedPaths };
    
    if (newExpanded[node.path]) {
      delete newExpanded[node.path];
      setExpandedPaths(newExpanded);
    } else {
      newExpanded[node.path] = true;
      setExpandedPaths(newExpanded);
    }
  };

  const renderTags = (tags?: { name: string }[]) => {
    if (!tags || tags.length === 0) return <span className="no-tags">-</span>;
    
    const MAX_VISIBLE = 3;
    const visibleTags = tags.slice(-MAX_VISIBLE);
    const hiddenCount = tags.length - MAX_VISIBLE;

    return (
      <div className="tags-container">
        {visibleTags.map((tag) => (
          <span key={tag.name} className="tag">
            {tag.name}
          </span>
        ))}
        {hiddenCount > 0 && (
          <TagsPopup tags={tags} />
        )}
      </div>
    );
  };

  const renderNode = (node: TreeNode, index: number) => {
    const isExpanded = expandedPaths[node.path];
    const isDirectory = node.type === 'directory';
    const indentation = node.level * 24;

    return (
      <div key={`${node.path}-${index}`} className="tree-node-wrapper">
        <div 
          className={`tree-node ${node.type}`}
          style={{ paddingLeft: `${16 + indentation}px` }}
          onClick={() => isDirectory && toggleExpand(node)}
        >
          <div className="node-expand">
            {isDirectory && (
              <span className={`expand-icon ${isExpanded ? 'expanded' : ''}`}>
                ▶
              </span>
            )}
          </div>
          
          <div className="node-icon">
            {isDirectory ? (
              <span className="icon-folder">{isExpanded ? '📂' : '📁'}</span>
            ) : (
              <span className="icon-repo">📦</span>
            )}
          </div>

          <div className="node-name">{node.name}</div>
          
          <div className="node-repo-count">
            {isDirectory ? node.repo_count ?? '-' : '-'}
          </div>
          
          <div className="node-tags">
            {renderTags(node.tags)}
          </div>
          
          <div className="node-size">{node.size_human}</div>
        </div>

        {isDirectory && isExpanded && (
          <ChildrenLoader 
            path={node.path} 
            loadChildren={loadChildren}
            expandedPaths={expandedPaths}
            setExpandedPaths={setExpandedPaths}
            renderTags={renderTags}
          />
        )}
      </div>
    );
  };

  if (loading && treeData.length === 0) {
    return <div className="loading">Loading...</div>;
  }

  if (error) {
    return <div className="error">{error}</div>;
  }

  return (
    <div className="tree-page">
      <div className="tree-header">
        <h1>Registry Tree</h1>
      </div>
      
      <div className="tree-table">
        <div className="tree-row header">
          <div className="tree-cell name-cell">Name</div>
          <div className="tree-cell">Repositories</div>
          <div className="tree-cell">Tags</div>
          <div className="tree-cell">Size</div>
        </div>
        
        <div className="tree-body">
          {treeData.map((node, index) => renderNode(node, index))}
        </div>
      </div>
    </div>
  );
}

function ChildrenLoader({ 
  path, 
  loadChildren, 
  expandedPaths, 
  setExpandedPaths,
  renderTags 
}: { 
  path: string;
  loadChildren: (path: string) => Promise<TreeNode[]>;
  expandedPaths: ExpandedPaths;
  setExpandedPaths: (paths: ExpandedPaths) => void;
  renderTags: (tags?: { name: string }[]) => ReactElement;
}) {
  const [children, setChildren] = useState<TreeNode[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let mounted = true;
    
    loadChildren(path).then((nodes) => {
      if (mounted) {
        setChildren(nodes);
        setLoading(false);
      }
    });

    return () => { mounted = false; };
  }, [path, loadChildren]);

  const toggleExpand = (node: TreeNode) => {
    if (node.type !== 'directory') return;

    const newExpanded = { ...expandedPaths };
    
    if (newExpanded[node.path]) {
      delete newExpanded[node.path];
      setExpandedPaths(newExpanded);
    } else {
      newExpanded[node.path] = true;
      setExpandedPaths(newExpanded);
    }
  };

  if (loading) {
    return (
      <div className="children-loader" style={{ paddingLeft: '40px' }}>
        Loading...
      </div>
    );
  }

  return (
    <div className="children-nodes">
      {children.map((node, index) => {
        const isExpanded = expandedPaths[node.path];
        const isDirectory = node.type === 'directory';
        const indentation = node.level * 24;

        return (
          <div key={`${node.path}-${index}`} className="tree-node-wrapper">
            <div 
              className={`tree-node ${node.type}`}
              style={{ paddingLeft: `${16 + indentation}px` }}
              onClick={() => isDirectory && toggleExpand(node)}
            >
              <div className="node-expand">
                {isDirectory && (
                  <span className={`expand-icon ${isExpanded ? 'expanded' : ''}`}>
                    ▶
                  </span>
                )}
              </div>
              
              <div className="node-icon">
                {isDirectory ? (
                  <span className="icon-folder">{isExpanded ? '📂' : '📁'}</span>
                ) : (
                  <span className="icon-repo">📦</span>
                )}
              </div>

              <div className="node-name">{node.name}</div>
              
              <div className="node-repo-count">
                {isDirectory ? node.repo_count ?? '-' : '-'}
              </div>
              
              <div className="node-tags">
                {renderTags(node.tags)}
              </div>
              
              <div className="node-size">{node.size_human}</div>
            </div>

            {isDirectory && isExpanded && (
              <ChildrenLoader 
                path={node.path} 
                loadChildren={loadChildren}
                expandedPaths={expandedPaths}
                setExpandedPaths={setExpandedPaths}
                renderTags={renderTags}
              />
            )}
          </div>
        );
      })}
    </div>
  );
}

function TagsPopup({ tags }: { tags: { name: string }[] }) {
  const [showPopup, setShowPopup] = useState(false);
  const [position, setPosition] = useState({ top: 0, left: 0 });

  const handleClick = (e: React.MouseEvent) => {
    e.stopPropagation();
    const rect = (e.target as HTMLElement).getBoundingClientRect();
    setPosition({
      top: rect.bottom + 4,
      left: rect.left,
    });
    setShowPopup(true);
  };

  useEffect(() => {
    if (!showPopup) return;

    const handleClickOutside = () => setShowPopup(false);
    document.addEventListener('click', handleClickOutside);
    return () => document.removeEventListener('click', handleClickOutside);
  }, [showPopup]);

  return (
    <>
      <button 
        className="tags-more" 
        onClick={handleClick}
      >
        +{tags.length - 3} more
      </button>
      
      {showPopup && (
        <div 
          className="tags-popup"
          style={{ 
            position: 'fixed', 
            top: position.top, 
            left: position.left 
          }}
        >
          <div className="tags-popup-header">All tags ({tags.length})</div>
          <div className="tags-popup-list">
            {tags.map((tag) => (
              <div key={tag.name} className="tags-popup-item">
                {tag.name}
              </div>
            ))}
          </div>
        </div>
      )}
    </>
  );
}
