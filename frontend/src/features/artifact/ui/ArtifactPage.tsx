import { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { api } from '../../../shared/api/client';
import type { ManifestResponse, LayersResponse, FilesystemResponse } from '../../../shared/api/types';
import './ArtifactPage.css';

type TabType = 'filesystem' | 'layers' | 'configuration';

export function ArtifactPage() {
  const { t } = useTranslation();
  const { repoPath, tag } = useParams<{ repoPath: string; tag: string }>();
  
  const [activeTab, setActiveTab] = useState<TabType>('filesystem');
  const [manifest, setManifest] = useState<ManifestResponse | null>(null);
  const [layers, setLayers] = useState<LayersResponse | null>(null);
  const [filesystem, setFilesystem] = useState<FilesystemResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const decodedRepo = repoPath ? decodeURIComponent(repoPath) : '';
  const decodedTag = tag ? decodeURIComponent(tag) : '';

  useEffect(() => {
    if (!decodedRepo || !decodedTag) return;
    
    const loadData = async () => {
      setLoading(true);
      setError(null);
      try {
        const manifestData = await api.manifest.get(decodedRepo, decodedTag);
        setManifest(manifestData);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load manifest');
      } finally {
        setLoading(false);
      }
    };

    loadData();
  }, [decodedRepo, decodedTag]);

  const loadLayers = async () => {
    if (!manifest) return;
    try {
      const layersData = await api.layers.get(manifest.digest);
      setLayers(layersData);
    } catch (err) {
      console.error('Failed to load layers:', err);
    }
  };

  const loadFilesystem = async () => {
    if (!decodedRepo || !decodedTag) return;
    try {
      const fsData = await api.filesystem.get(decodedRepo, decodedTag);
      setFilesystem(fsData);
    } catch (err) {
      console.error('Failed to load filesystem:', err);
    }
  };

  useEffect(() => {
    if (activeTab === 'layers' && !layers) {
      loadLayers();
    }
    if (activeTab === 'filesystem' && !filesystem) {
      loadFilesystem();
    }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeTab, manifest]);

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
        {manifest && (
          <div className="artifact-digest">
            {t('artifact.digest')}: {manifest.digest}
          </div>
        )}
      </div>

      <div className="artifact-tabs">
        <button
          className={`tab-button ${activeTab === 'filesystem' ? 'active' : ''}`}
          onClick={() => setActiveTab('filesystem')}
        >
          {t('artifact.filesystem')}
        </button>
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
      </div>

      <div className="artifact-content">
        {activeTab === 'filesystem' && (
          <FilesystemTab 
            data={filesystem} 
            loading={!filesystem && activeTab === 'filesystem'} 
          />
        )}
        {activeTab === 'layers' && (
          <LayersTab 
            data={layers} 
            loading={!layers && activeTab === 'layers'}
          />
        )}
        {activeTab === 'configuration' && (
          <ConfigurationTab manifest={manifest} />
        )}
      </div>
    </div>
  );
}

function FilesystemTab({ data, loading }: { data: FilesystemResponse | null; loading: boolean }) {
  const { t } = useTranslation();

  if (loading) {
    return <div className="tab-loading">{t('common.loading')}</div>;
  }

  if (!data || data.nodes.length === 0) {
    return <div className="tab-empty">{t('artifact.noFiles')}</div>;
  }

  return (
    <div className="filesystem-table">
      <div className="table-header">
        <div className="cell name-cell">{t('tree.name')}</div>
        <div className="cell">{t('tree.size')}</div>
        <div className="cell">Permissions</div>
        <div className="cell">UID:GID</div>
      </div>
      <div className="table-body">
        {data.nodes.map((node, index) => (
          <div key={`${node.path}-${index}`} className={`table-row ${node.type}`}>
            <div className="cell name-cell">
              <span className="node-icon">
                {node.type === 'directory' ? '📁' : '📄'}
              </span>
              {node.name}
            </div>
            <div className="cell">{node.size_human}</div>
            <div className="cell">{node.permissions || '-'}</div>
            <div className="cell">
              {node.uid !== undefined && node.gid !== undefined 
                ? `${node.uid}:${node.gid}` 
                : '-'}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

function LayersTab({ data, loading }: { data: LayersResponse | null; loading: boolean }) {
  const { t } = useTranslation();

  if (loading) {
    return <div className="tab-loading">{t('common.loading')}</div>;
  }

  if (!data || data.layers.length === 0) {
    return <div className="tab-empty">{t('artifact.noLayers')}</div>;
  }

  return (
    <div className="layers-table">
      <div className="table-header">
        <div className="cell">#</div>
        <div className="cell digest-cell">Digest</div>
        <div className="cell">{t('tree.size')}</div>
        <div className="cell">Command</div>
      </div>
      <div className="table-body">
        {data.layers.map((layer) => (
          <div key={layer.digest} className="table-row">
            <div className="cell">{layer.index}</div>
            <div className="cell digest-cell">
              <span className="digest">{layer.digest}</span>
            </div>
            <div className="cell">{layer.size_human}</div>
            <div className="cell command-cell">{layer.command}</div>
          </div>
        ))}
      </div>
      <div className="layers-total">
        Total: {data.total_size_human}
      </div>
    </div>
  );
}

function ConfigurationTab({ manifest }: { manifest: ManifestResponse | null }) {
  if (!manifest) {
    return <div className="tab-loading">Loading...</div>;
  }

  const configItems = [
    { label: 'Repository', value: manifest.repository },
    { label: 'Tag', value: manifest.tag },
    { label: 'Architecture', value: manifest.architecture },
    { label: 'OS', value: manifest.os },
    { label: 'OS Version', value: manifest.os_version || '-' },
    { label: 'Size', value: manifest.size_human },
    { label: 'Layer Count', value: manifest.layer_count },
  ];

  return (
    <div className="configuration-table">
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
  );
}
