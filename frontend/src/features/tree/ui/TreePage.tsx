import { useState, useEffect, useCallback, useRef, type ReactElement } from 'react';
import { Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { api } from '../../../shared/api/client';
import { getErrorMessage } from '../../../shared/lib/errors';
import type { TreeNode, TreeResponse } from '../../../shared/api/types';
import './TreePage.css';

interface ExpandedPaths {
  [path: string]: boolean;
}

type SortField = 'name' | 'repo_count' | 'size' | 'reuse';
type SortDirection = 'asc' | 'desc';

export function TreePage() {
  const { t } = useTranslation();
  const [treeData, setTreeData] = useState<TreeNode[]>([]);
  const [expandedPaths, setExpandedPaths] = useState<ExpandedPaths>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [sortField, setSortField] = useState<SortField>('name');
  const [sortDirection, setSortDirection] = useState<SortDirection>('asc');
  const [searchQuery, setSearchQuery] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');

  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setDebouncedSearch(searchQuery);
    }, 300);
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, [searchQuery]);

  const loadRoot = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data: TreeResponse = await api.tree.getRoot(1, 20, debouncedSearch || undefined);
      setTreeData(data.nodes);
    } catch (err) {
      setError(getErrorMessage(t, err));
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, t]);

  const loadChildren = useCallback(async (path: string) => {
    try {
      const data: TreeResponse = await api.tree.getChildren(path, 1, 20, debouncedSearch || undefined);
      return data.nodes;
    } catch (err) {
      console.error('Failed to load children:', err);
      return [];
    }
  }, [debouncedSearch]);

  useEffect(() => {
    loadRoot();
  }, [loadRoot]);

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

  const handleSort = (field: SortField) => {
    if (sortField === field) {
      setSortDirection(sortDirection === 'asc' ? 'desc' : 'asc');
    } else {
      setSortField(field);
      setSortDirection('asc');
    }
  };

  const sortedData = (Array.isArray(treeData) ? [...treeData] : []).sort((a, b) => {
    let comparison = 0;
    
    if (sortField === 'name') {
      comparison = a.name.localeCompare(b.name);
    } else if (sortField === 'repo_count') {
      const aCount = a.repo_count ?? 0;
      const bCount = b.repo_count ?? 0;
      comparison = aCount - bCount;
    } else if (sortField === 'size') {
      comparison = a.size - b.size;
    } else if (sortField === 'reuse') {
      const aVal = a.reuse_coefficient ?? -1;
      const bVal = b.reuse_coefficient ?? -1;
      comparison = aVal - bVal;
    }
    
    return sortDirection === 'asc' ? comparison : -comparison;
  });

  const renderSortIcon = (field: SortField) => {
    if (sortField !== field) {
      return <span className="sort-icon">↕</span>;
    }
    return <span className="sort-icon active">{sortDirection === 'asc' ? '▲' : '▼'}</span>;
  };

  const renderTags = (tags?: { name: string }[], repoPath?: string) => {
    if (!tags || tags.length === 0) return <span className="no-tags">-</span>;
    
    const MAX_VISIBLE = 3;
    const visibleTags = tags.slice(-MAX_VISIBLE);
    const hiddenCount = tags.length - MAX_VISIBLE;

    return (
      <div className="tags-container">
        {visibleTags.map((tag) => (
          <Link 
            key={tag.name} 
            to={`/artifact/${encodeURIComponent(repoPath || '')}/${encodeURIComponent(tag.name)}`}
            className="tag"
            onClick={(e) => e.stopPropagation()}
          >
            {tag.name}
          </Link>
        ))}
        {hiddenCount > 0 && (
          <TagsPopup tags={tags} repoPath={repoPath} />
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

          <div className="node-name">
            {isDirectory ? (
              node.name
            ) : (
              <Link 
                to={`/artifact/${encodeURIComponent(node.path)}/${encodeURIComponent(node.tags?.[node.tags.length - 1]?.name || 'latest')}`}
                className="repo-link"
                onClick={(e) => e.stopPropagation()}
              >
                {node.name}
              </Link>
            )}
          </div>
          
          <div className="node-repo-count">
            {isDirectory ? node.repo_count ?? '-' : '-'}
          </div>
          
          <div className="node-tags">
            {renderTags(node.tags, node.path)}
          </div>
          
          <div className="node-size">{node.size_human}</div>
          
          <div className="node-reuse">
            {!isDirectory && node.reuse_coefficient != null ? (
              <ReuseBar coefficient={node.reuse_coefficient} savings={node.storage_savings_bytes} />
            ) : (
              <span className="no-tags">-</span>
            )}
          </div>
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
    return <div className="loading">{t('common.loading')}</div>;
  }

  if (error) {
    return <div className="error">{error}</div>;
  }

  return (
    <div className="tree-page">
      <div className="tree-header">
        <h1>{t('tree.title')}</h1>
      </div>

      <div className="tree-search">
        <input
          type="text"
          className="tree-search-input"
          placeholder={t('artifact.filterByName')}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
        />
      </div>
      
      <div className="tree-table">
        <div className="tree-row header">
          <div className="tree-cell name-cell">
            {t('tree.name')}
          </div>
          <div className="tree-cell sortable" onClick={() => handleSort('repo_count')}>
            {t('tree.repositories')}
            {renderSortIcon('repo_count')}
          </div>
          <div className="tree-cell">
            {t('tree.tags')}
          </div>
          <div className="tree-cell sortable" onClick={() => handleSort('size')}>
            {t('tree.size')}
            {renderSortIcon('size')}
          </div>
          <div className="tree-cell sortable" onClick={() => handleSort('reuse')}>
            Reuse
            {renderSortIcon('reuse')}
          </div>
        </div>
        
        <div className="tree-body">
          {sortedData.map((node, index) => renderNode(node, index))}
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
  renderTags: (tags?: { name: string }[], repoPath?: string) => ReactElement;
}) {
  const { t } = useTranslation();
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
        {t('common.loading')}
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

              <div className="node-name">
                {isDirectory ? (
                  node.name
                ) : (
                  <Link 
                    to={`/artifact/${encodeURIComponent(node.path)}/${encodeURIComponent(node.tags?.[node.tags.length - 1]?.name || 'latest')}`}
                    className="repo-link"
                    onClick={(e) => e.stopPropagation()}
                  >
                    {node.name}
                  </Link>
                )}
              </div>
              
              <div className="node-repo-count">
                {isDirectory ? node.repo_count ?? '-' : '-'}
              </div>
              
              <div className="node-tags">
                {renderTags(node.tags, node.path)}
              </div>
              
              <div className="node-size">{node.size_human}</div>
              
              <div className="node-reuse">
                {!isDirectory && node.reuse_coefficient != null ? (
                  <ReuseBar coefficient={node.reuse_coefficient} savings={node.storage_savings_bytes} />
                ) : (
                  <span className="no-tags">-</span>
                )}
              </div>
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

function TagsPopup({ tags, repoPath }: { tags: { name: string }[]; repoPath?: string }) {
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
              <Link 
                key={tag.name} 
to={`/artifact/${encodeURIComponent(repoPath || '')}/${encodeURIComponent(tag.name)}`}
                className="tags-popup-item"
                onClick={(e) => e.stopPropagation()}
              >
                {tag.name}
              </Link>
            ))}
          </div>
        </div>
      )}
    </>
  );
}

function ReuseBar({ coefficient, savings }: { coefficient: number; savings?: number }) {
  const pct = Math.round(coefficient * 100);
  const colorClass =
    coefficient >= 0.5 ? 'lrc-high' :
    coefficient >= 0.2 ? 'lrc-moderate' :
    'lrc-low';

  const label =
    coefficient >= 0.5 ? 'High reuse' :
    coefficient >= 0.2 ? 'Moderate reuse' :
    'Low reuse';

  return (
    <div className="reuse-bar-cell" title={`${label}${savings != null ? ` — Saved: ~${(savings / (1024 * 1024)).toFixed(1)} MB` : ''}`}>
      <span className="reuse-value">{coefficient.toFixed(2)}</span>
      <div className="reuse-bar-wrap">
        <div className={`reuse-bar ${colorClass}`} style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}
