import { useState, useEffect, useCallback } from 'react';
import { useParams, Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Radar, RadarChart, PolarGrid, PolarAngleAxis, ResponsiveContainer, Tooltip } from 'recharts';
import { api } from '../../../shared/api/client';
import type { ArtifactResponse, FilesystemLayerResponse, LayerStatsResponse, LayersUsageResponse } from '../../../shared/api/types';
import './ArtifactPage.css';

type TabType = 'layers' | 'configuration' | 'analytics';

interface ExpandedPaths {
  [path: string]: boolean;
}

export function ArtifactPage() {
  const { t } = useTranslation();
  const { repoPath, tag } = useParams<{ repoPath: string; tag: string }>();

  const [activeTab, setActiveTab] = useState<TabType>('layers');
  const [artifact, setArtifact] = useState<ArtifactResponse | null>(null);
  const [fsData, setFsData] = useState<FilesystemLayerResponse | null>(null);
  const [layerStats, setLayerStats] = useState<LayerStatsResponse | null>(null);
  const [layersUsage, setLayersUsage] = useState<LayersUsageResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedLayer, setSelectedLayer] = useState<number>(1);
  const [expandedPaths, setExpandedPaths] = useState<ExpandedPaths>({});
  const [filterName, setFilterName] = useState('');
  const [filterSize, setFilterSize] = useState('');

  const decodedRepo = repoPath ? decodeURIComponent(repoPath) : '';
  const decodedTag = tag ? decodeURIComponent(tag) : '';

  const loadArtifact = useCallback(async () => {
    if (!decodedRepo || !decodedTag) return;
    setLoading(true);
    setError(null);
    try {
      const data = await api.artifact.get(decodedRepo, decodedTag);
      setArtifact(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load artifact');
    } finally {
      setLoading(false);
    }
  }, [decodedRepo, decodedTag]);

  const loadFs = useCallback(async (layer: number) => {
    if (!decodedRepo || !decodedTag) return;
    try {
      const filter = filterName || undefined;
      const data = await api.artifact.getFs(decodedRepo, decodedTag, layer, filter, 'all', 1, 100);
      setFsData(data);
    } catch (err) {
      console.error('Failed to load filesystem:', err);
    }
  }, [decodedRepo, decodedTag, filterName]);

  const loadLayerStats = useCallback(async () => {
    if (!decodedRepo || !decodedTag) return;
    try {
      const data = await api.artifact.getLayerStats(decodedRepo, decodedTag);
      setLayerStats(data);
    } catch (err) {
      console.error('Failed to load layer stats:', err);
    }
  }, [decodedRepo, decodedTag]);

  const loadLayersUsage = useCallback(async () => {
    if (!decodedRepo) return;
    try {
      const data = await api.artifact.getLayersUsage(decodedRepo);
      setLayersUsage(data);
    } catch (err) {
      console.error('Failed to load layers usage:', err);
    }
  }, [decodedRepo]);

  useEffect(() => {
    loadArtifact();
  }, [loadArtifact]);

  useEffect(() => {
    if (activeTab === 'layers') {
      loadFs(selectedLayer);
    }
  }, [activeTab, selectedLayer, loadFs]);

  useEffect(() => {
    if (activeTab === 'analytics') {
      loadLayerStats();
      loadLayersUsage();
    }
  }, [activeTab, loadLayerStats, loadLayersUsage]);

  const toggleExpand = (path: string) => {
    const newExpanded = { ...expandedPaths };
    if (newExpanded[path]) {
      delete newExpanded[path];
    } else {
      newExpanded[path] = true;
    }
    setExpandedPaths(newExpanded);
  };

  const handleLayerSelect = (layerIndex: number) => {
    setSelectedLayer(layerIndex);
    setExpandedPaths({});
  };

  if (loading) {
    return (
      <div className="artifact-page">
        <div className="loading">{t('common.loading')}</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="artifact-page">
        <div className="error">{error}</div>
      </div>
    );
  }

  return (
    <div className="artifact-page">
      <div className="artifact-header">
        <Link to="/" className="back-link">← {t('tree.title')}</Link>
        <h1 className="artifact-title">{decodedRepo}:{decodedTag}</h1>
        {artifact && (
          <div className="artifact-meta">
            <span className="artifact-digest">{artifact.digest}</span>
            <span className="artifact-size">{artifact.size_human}</span>
            <span className="artifact-arch">{artifact.architecture}</span>
          </div>
        )}
      </div>

      <div className="artifact-tabs">
        <button
          className={`tab-button ${activeTab === 'layers' ? 'active' : ''}`}
          onClick={() => setActiveTab('layers')}
        >
          {t('artifact.layers')}
        </button>
        <button
          className={`tab-button ${activeTab === 'configuration' ? 'active' : ''}`}
          onClick={() => setActiveTab('configuration')}
        >
          {t('artifact.configuration')}
        </button>
        <button
          className={`tab-button ${activeTab === 'analytics' ? 'active' : ''}`}
          onClick={() => setActiveTab('analytics')}
        >
          {t('artifact.analytics')}
        </button>
      </div>

      <div className="artifact-content">
        {activeTab === 'layers' && artifact && (
          <LayersView
            artifact={artifact}
            selectedLayer={selectedLayer}
            fsData={fsData}
            expandedPaths={expandedPaths}
            filterName={filterName}
            filterSize={filterSize}
            onLayerSelect={handleLayerSelect}
            onToggleExpand={toggleExpand}
            onFilterNameChange={setFilterName}
            onFilterSizeChange={setFilterSize}
          />
        )}
        {activeTab === 'configuration' && artifact && (
          <ConfigurationView artifact={artifact} />
        )}
        {activeTab === 'analytics' && (
          <AnalyticsView
            layerStats={layerStats}
            layersUsage={layersUsage}
          />
        )}
      </div>
    </div>
  );
}

function LayersView({
  artifact,
  selectedLayer,
  fsData,
  expandedPaths,
  filterName,
  filterSize,
  onLayerSelect,
  onToggleExpand,
  onFilterNameChange,
  onFilterSizeChange,
}: {
  artifact: ArtifactResponse;
  selectedLayer: number;
  fsData: FilesystemLayerResponse | null;
  expandedPaths: ExpandedPaths;
  filterName: string;
  filterSize: string;
  onLayerSelect: (index: number) => void;
  onToggleExpand: (path: string) => void;
  onFilterNameChange: (value: string) => void;
  onFilterSizeChange: (value: string) => void;
}) {
  const { t } = useTranslation();

  const formatBytes = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const filteredNodes = fsData?.nodes.filter(node => {
    if (filterName && !node.name.toLowerCase().includes(filterName.toLowerCase())) {
      return false;
    }
    if (filterSize) {
      const filterBytes = parseInt(filterSize) * 1024 * 1024;
      if (node.size < filterBytes) return false;
    }
    return true;
  }) || [];

  return (
    <div className="layers-view">
      <div className="layers-left">
        <div className="layers-list-header">
          <h3>{t('artifact.layers')}</h3>
        </div>
        <div className="layers-list">
          {artifact.layer_sizes.map((size, index) => (
            <div
              key={index}
              className={`layer-item ${selectedLayer === index + 1 ? 'selected' : ''}`}
              onClick={() => onLayerSelect(index + 1)}
            >
              <div className="layer-index">Layer {index + 1}</div>
              <div className="layer-size">{formatBytes(size)}</div>
              <div className="layer-bar">
                <div
                  className="layer-bar-fill"
                  style={{ width: `${(size / Math.max(...artifact.layer_sizes)) * 100}%` }}
                />
              </div>
            </div>
          ))}
        </div>
        <div className="artifact-summary">
          <div className="summary-item">
            <span className="summary-label">{t('artifact.layerCount')}</span>
            <span className="summary-value">{artifact.layer_count}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">{t('artifact.fileCount')}</span>
            <span className="summary-value">{artifact.total_file_count ?? '-'}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">{t('artifact.totalSize')}</span>
            <span className="summary-value">{artifact.size_human}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">{t('artifact.overwrittenBytes')}</span>
            <span className="summary-value">{artifact.overwritten_bytes ? formatBytes(artifact.overwritten_bytes) : '-'}</span>
          </div>
        </div>
      </div>

      <div className="layers-right">
        <div className="fs-filters">
          <input
            type="text"
            placeholder={t('artifact.filterByName')}
            value={filterName}
            onChange={(e) => onFilterNameChange(e.target.value)}
            className="filter-input"
          />
          <input
            type="text"
            placeholder={t('artifact.filterBySize')}
            value={filterSize}
            onChange={(e) => onFilterSizeChange(e.target.value)}
            className="filter-input"
          />
        </div>
        <div className="fs-tree">
          {fsData ? (
            <FsTree
              nodes={filteredNodes}
              expandedPaths={expandedPaths}
              onToggleExpand={onToggleExpand}
            />
          ) : (
            <div className="fs-loading">{t('common.loading')}</div>
          )}
        </div>
      </div>
    </div>
  );
}

function FsTree({
  nodes,
  expandedPaths,
  onToggleExpand,
}: {
  nodes: FilesystemLayerResponse['nodes'];
  expandedPaths: ExpandedPaths;
  onToggleExpand: (path: string) => void;
}) {
  if (!nodes || nodes.length === 0) {
    return <div className="fs-empty">No files</div>;
  }

  return (
    <div className="fs-tree-container">
      {nodes.map((node, index) => (
        <FsNode
          key={`${node.path}-${index}`}
          node={node}
          depth={0}
          expandedPaths={expandedPaths}
          onToggleExpand={onToggleExpand}
        />
      ))}
    </div>
  );
}

function FsNode({
  node,
  depth,
  expandedPaths,
  onToggleExpand,
}: {
  node: FilesystemLayerResponse['nodes'][0];
  depth: number;
  expandedPaths: ExpandedPaths;
  onToggleExpand: (path: string) => void;
}) {
  const isExpanded = expandedPaths[node.path];
  const isDirectory = node.type === 'directory';

  const getChangeTypeClass = (changeType: string) => {
    switch (changeType) {
      case 'added': return 'change-added';
      case 'modified': return 'change-modified';
      case 'removed': return 'change-removed';
      default: return '';
    }
  };

  return (
    <div className="fs-node-wrapper">
      <div
        className={`fs-node ${node.type} ${getChangeTypeClass(node.change_type)}`}
        style={{ paddingLeft: `${depth * 20}px` }}
        onClick={() => isDirectory && onToggleExpand(node.path)}
      >
        <div className="fs-node-expand">
          {isDirectory && (
            <span className={`expand-icon ${isExpanded ? 'expanded' : ''}`}>
              ▶
            </span>
          )}
        </div>
        <div className="fs-node-icon">
          {isDirectory ? (isExpanded ? '📂' : '📁') : '📄'}
        </div>
        <div className="fs-node-name">{node.name}</div>
        <div className="fs-node-size">{node.size_human}</div>
        <div className={`fs-node-change ${getChangeTypeClass(node.change_type)}`}>
          {node.change_type}
        </div>
      </div>
      {isDirectory && isExpanded && node.children && (
        <div className="fs-children">
          {node.children.map((child, index) => (
            <FsNode
              key={`${child.path}-${index}`}
              node={child}
              depth={depth + 1}
              expandedPaths={expandedPaths}
              onToggleExpand={onToggleExpand}
            />
          ))}
        </div>
      )}
    </div>
  );
}

function ConfigurationView({ artifact }: { artifact: ArtifactResponse }) {
  const [openSection, setOpenSection] = useState<string | null>('config');

  const toggleSection = (section: string) => {
    setOpenSection(openSection === section ? null : section);
  };

  const configItems = [
    { label: 'Repository', value: artifact.repository },
    { label: 'Tag', value: artifact.tag },
    { label: 'Architecture', value: artifact.architecture },
    { label: 'OS', value: artifact.os },
    { label: 'OS Version', value: artifact.os_version || '-' },
    { label: 'Size', value: artifact.size_human },
    { label: 'Layer Count', value: artifact.layer_count },
    { label: 'Digest', value: artifact.digest },
  ];

  return (
    <div className="configuration-view">
      <div className="config-table">
        <div className="table-header">
          <div className="cell">Property</div>
          <div className="cell">Value</div>
        </div>
        <div className="table-body">
          {configItems.map((item) => (
            <div key={item.label} className="table-row">
              <div className="cell label-cell">{item.label}</div>
              <div className="cell value-cell">{item.value}</div>
            </div>
          ))}
        </div>
      </div>

      <div className="accordion-section">
        <button
          className={`accordion-header ${openSection === 'config' ? 'open' : ''}`}
          onClick={() => toggleSection('config')}
        >
          <span className="accordion-icon">{openSection === 'config' ? '▼' : '▶'}</span>
          Config
        </button>
        {openSection === 'config' && (
          <div className="accordion-content">
            <pre className="json-content">
              {JSON.stringify(artifact.config, null, 2)}
            </pre>
          </div>
        )}
      </div>

      <div className="accordion-section">
        <button
          className={`accordion-header ${openSection === 'annotations' ? 'open' : ''}`}
          onClick={() => toggleSection('annotations')}
        >
          <span className="accordion-icon">{openSection === 'annotations' ? '▼' : '▶'}</span>
          Annotations
        </button>
        {openSection === 'annotations' && (
          <div className="accordion-content">
            <pre className="json-content">
              {JSON.stringify(artifact.annotations, null, 2)}
            </pre>
          </div>
        )}
      </div>

      <div className="accordion-section">
        <button
          className={`accordion-header ${openSection === 'subject' ? 'open' : ''}`}
          onClick={() => toggleSection('subject')}
        >
          <span className="accordion-icon">{openSection === 'subject' ? '▼' : '▶'}</span>
          Subject
        </button>
        {openSection === 'subject' && (
          <div className="accordion-content">
            <pre className="json-content">
              {artifact.subject || 'No subject'}
            </pre>
          </div>
        )}
      </div>
    </div>
  );
}

function AnalyticsView({
  layerStats,
  layersUsage,
}: {
  layerStats: LayerStatsResponse | null;
  layersUsage: LayersUsageResponse | null;
}) {
  const { t } = useTranslation();

  const formatBytes = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  return (
    <div className="analytics-view">
      <div className="analytics-section">
        <h3>{t('artifact.layerDistribution')}</h3>
        {layerStats ? (
          <div className="radar-chart-container">
            <ResponsiveContainer width="100%" height={300}>
              <RadarChart data={layerStats.layers}>
                <PolarGrid />
                <PolarAngleAxis dataKey="index" />
                <Radar
                  name="Size"
                  dataKey="percent"
                  stroke="#3b82f6"
                  fill="#3b82f6"
                  fillOpacity={0.6}
                />
                <Tooltip
                  formatter={(value) => {
                    const numValue = typeof value === 'number' ? value : 0;
                    return [`${numValue.toFixed(1)}%`, 'Percentage'];
                  }}
                  labelFormatter={(index) => `Layer ${index}`}
                />
              </RadarChart>
            </ResponsiveContainer>
            <div className="radar-legend">
              {layerStats.layers.map((layer) => (
                <div key={layer.index} className="legend-item">
                  <span>Layer {layer.index}: {formatBytes(layer.size)} ({layer.percent.toFixed(1)}%)</span>
                </div>
              ))}
            </div>
          </div>
        ) : (
          <div className="analytics-loading">{t('common.loading')}</div>
        )}
      </div>

      <div className="analytics-section">
        <h3>{t('artifact.layersUsage')}</h3>
        {layersUsage ? (
          <div className="layers-usage-table-container">
            <table className="layers-usage-table">
              <thead>
                <tr>
                  <th>Layer</th>
                  {layersUsage.tags.map((tag) => (
                    <th key={tag}>{tag}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {layersUsage.layers.map((layer) => (
                  <tr key={layer.index}>
                    <td className="layer-cell">
                      Layer {layer.index}
                      <span className="layer-size">{formatBytes(layer.size)}</span>
                    </td>
                    {layersUsage.tags.map((tag) => (
                      <td key={tag} className="usage-cell">
                        {layer.used_by.includes(tag) ? (
                          <span className="usage-mark">●</span>
                        ) : (
                          <span className="usage-empty">-</span>
                        )}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="analytics-loading">{t('common.loading')}</div>
        )}
      </div>
    </div>
  );
}