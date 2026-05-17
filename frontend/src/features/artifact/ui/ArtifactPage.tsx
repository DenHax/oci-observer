import { useState, useEffect, useCallback } from "react";
import { useParams, Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import {
  Radar,
  RadarChart,
  PolarGrid,
  PolarAngleAxis,
  ResponsiveContainer,
  Tooltip,
} from "recharts";
import { api } from "../../../shared/api/client";
import type {
  ArtifactResponse,
  FilesystemLayerResponse,
  LayerStatsResponse,
  LayersUsageResponse,
} from "../../../shared/api/types";
import "./ArtifactPage.css";

type TabType = "layers" | "filesystem" | "analytics";

interface ExpandedPaths {
  [path: string]: boolean;
}

export function ArtifactPage() {
  const { t } = useTranslation();
  const { repoPath, tag } = useParams<{ repoPath: string; tag: string }>();

  const [activeTab, setActiveTab] = useState<TabType>("layers");
  const [artifact, setArtifact] = useState<ArtifactResponse | null>(null);
  const [fsData, setFsData] = useState<FilesystemLayerResponse | null>(null);
  const [layerStats, setLayerStats] = useState<LayerStatsResponse | null>(null);
  const [layersUsage, setLayersUsage] = useState<LayersUsageResponse | null>(
    null,
  );
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedLayer, setSelectedLayer] = useState<number>(1);
  const [fsMode, setFsMode] = useState<"full" | "diff">("full");
  const [expandedPaths, setExpandedPaths] = useState<ExpandedPaths>({});
  const [filterName, setFilterName] = useState("");
  const [filterType, setFilterType] = useState<"all" | "file" | "directory">(
    "all",
  );

  const decodedRepo = repoPath ? decodeURIComponent(repoPath) : "";
  const decodedTag = tag ? decodeURIComponent(tag) : "";

  const loadArtifact = useCallback(async () => {
    if (!decodedRepo || !decodedTag) return;
    setLoading(true);
    setError(null);
    try {
      const data = await api.artifact.get(decodedRepo, decodedTag);
      setArtifact(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load artifact");
    } finally {
      setLoading(false);
    }
  }, [decodedRepo, decodedTag]);

  const loadFs = useCallback(
    async (layer: number) => {
      if (!decodedRepo || !decodedTag) return;
      try {
        const filter = filterName || undefined;
        const type = filterType === "all" ? undefined : filterType;
        const data = await api.artifact.getFs(
          decodedRepo,
          decodedTag,
          layer,
          filter,
          type,
          fsMode,
          1,
          100,
        );
        setFsData(data);
      } catch (err) {
        console.error("Failed to load filesystem:", err);
      }
    },
    [decodedRepo, decodedTag, filterName, filterType, fsMode],
  );

  const loadLayerStats = useCallback(async () => {
    if (!decodedRepo || !decodedTag) return;
    try {
      const data = await api.artifact.getLayerStats(decodedRepo, decodedTag);
      setLayerStats(data);
    } catch (err) {
      console.error("Failed to load layer stats:", err);
    }
  }, [decodedRepo, decodedTag]);

  const loadLayersUsage = useCallback(async () => {
    if (!decodedRepo) return;
    try {
      const data = await api.artifact.getLayersUsage(decodedRepo);
      setLayersUsage(data);
    } catch (err) {
      console.error("Failed to load layers usage:", err);
    }
  }, [decodedRepo]);

  useEffect(() => {
    loadArtifact();
  }, [loadArtifact]);

  useEffect(() => {
    if (activeTab === "filesystem") {
      loadFs(selectedLayer);
    }
  }, [activeTab, selectedLayer, fsMode, loadFs]);

  useEffect(() => {
    if (activeTab === "analytics") {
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
        <div className="loading">{t("common.loading")}</div>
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
      <ArtifactHeader
        artifact={artifact}
        decodedRepo={decodedRepo}
        decodedTag={decodedTag}
      />

      <div className="artifact-tabs">
        <button
          className={`tab-button ${activeTab === "layers" ? "active" : ""}`}
          onClick={() => setActiveTab("layers")}
        >
          {t("artifact.layers")}
        </button>
        <button
          className={`tab-button ${activeTab === "filesystem" ? "active" : ""}`}
          onClick={() => setActiveTab("filesystem")}
        >
          {t("artifact.filesystem")}
        </button>
        <button
          className={`tab-button ${activeTab === "analytics" ? "active" : ""}`}
          onClick={() => setActiveTab("analytics")}
        >
          {t("artifact.analytics")}
        </button>
      </div>

      <div className="artifact-content">
        {activeTab === "layers" && artifact && (
          <LayersView
            artifact={artifact}
            selectedLayer={selectedLayer}
            onLayerSelect={handleLayerSelect}
          />
        )}
        {activeTab === "filesystem" && artifact && (
          <FilesystemView
            artifact={artifact}
            selectedLayer={selectedLayer}
            fsMode={fsMode}
            onFsModeChange={setFsMode}
            fsData={fsData}
            expandedPaths={expandedPaths}
            filterName={filterName}
            filterType={filterType}
            onLayerSelect={handleLayerSelect}
            onToggleExpand={toggleExpand}
            onFilterNameChange={setFilterName}
            onFilterTypeChange={setFilterType}
          />
        )}
        {activeTab === "analytics" && (
          <AnalyticsView layerStats={layerStats} layersUsage={layersUsage} />
        )}
      </div>
    </div>
  );
}

function ArtifactHeader({
  artifact,
  decodedRepo,
  decodedTag,
}: {
  artifact: ArtifactResponse | null;
  decodedRepo: string;
  decodedTag: string;
}) {
  const { t } = useTranslation();
  const [openSection, setOpenSection] = useState<string | null>("config");

  if (!artifact) return null;

  const toggleSection = (section: string) => {
    setOpenSection(openSection === section ? null : section);
  };

  return (
    <div className="artifact-header">
      <Link to="/" className="back-link">
        ← {t("tree.title")}
      </Link>
      <h1 className="artifact-title">
        {decodedRepo}:{decodedTag}
      </h1>

      <div className="artifact-meta-grid">
        <div className="meta-item">
          <span className="meta-label">{t("artifact.architecture")}</span>
          <span className="meta-value">{artifact.architecture}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">{t("artifact.os")}</span>
          <span className="meta-value">{artifact.os}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">{t("artifact.size")}</span>
          <span className="meta-value">{artifact.size_human}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">{t("artifact.layerCount")}</span>
          <span className="meta-value">{artifact.layer_count}</span>
        </div>
      </div>

      <div className="artifact-accordions">
        <AccordionSection
          title={t("artifact.configuration")}
          isOpen={openSection === "config"}
          onToggle={() => toggleSection("config")}
        >
          <ConfigContent config={artifact.config} />
        </AccordionSection>

        <AccordionSection
          title={t("artifact.annotations")}
          isOpen={openSection === "annotations"}
          onToggle={() => toggleSection("annotations")}
        >
          <pre className="json-content">
            {JSON.stringify(artifact.annotations, null, 2)}
          </pre>
        </AccordionSection>

        {artifact.subject && (
          <AccordionSection
            title={t("artifact.subject")}
            isOpen={openSection === "subject"}
            onToggle={() => toggleSection("subject")}
          >
            <pre className="json-content">{artifact.subject}</pre>
          </AccordionSection>
        )}
      </div>
    </div>
  );
}

function AccordionSection({
  title,
  isOpen,
  onToggle,
  children,
}: {
  title: string;
  isOpen: boolean;
  onToggle: () => void;
  children: React.ReactNode;
}) {
  return (
    <div className="accordion-section">
      <button
        className={`accordion-header ${isOpen ? "open" : ""}`}
        onClick={onToggle}
      >
        <span className="accordion-icon">{isOpen ? "▼" : "▶"}</span>
        {title}
      </button>
      {isOpen && <div className="accordion-content">{children}</div>}
    </div>
  );
}

function ConfigContent({ config }: { config: ArtifactResponse["config"] }) {
  const { t } = useTranslation();

  return (
    <div className="config-content">
      <div className="config-table">
        <div className="config-row">
          <span className="config-label">Working Dir</span>
          <span className="config-value">{config.working_dir || "-"}</span>
        </div>
        <div className="config-row">
          <span className="config-label">User</span>
          <span className="config-value">{config.user || "-"}</span>
        </div>
        {config.cmd && (
          <div className="config-row">
            <span className="config-label">CMD</span>
            <span className="config-value">{config.cmd.join(" ")}</span>
          </div>
        )}
        {config.entrypoint && (
          <div className="config-row">
            <span className="config-label">Entrypoint</span>
            <span className="config-value">{config.entrypoint.join(" ")}</span>
          </div>
        )}
      </div>

      {config.env && config.env.length > 0 && (
        <div className="config-section">
          <h4 className="config-section-title">{t("artifact.env")}</h4>
          <div className="env-table">
            <div className="env-header">
              <span>Key</span>
              <span>Value</span>
            </div>
            {config.env.map((envVar, idx) => {
              const [key, ...valueParts] = envVar.split("=");
              return (
                <div key={idx} className="env-row">
                  <span className="env-key">{key}</span>
                  <span className="env-value">{valueParts.join("=")}</span>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {config.volumes && Object.keys(config.volumes).length > 0 && (
        <div className="config-section">
          <h4 className="config-section-title">{t("artifact.volumes")}</h4>
          <div className="volumes-list">
            {Object.keys(config.volumes).map((vol) => (
              <div key={vol} className="volume-item">
                {vol}
              </div>
            ))}
          </div>
        </div>
      )}

      {config.exposed_ports && Object.keys(config.exposed_ports).length > 0 && (
        <div className="config-section">
          <h4 className="config-section-title">{t("artifact.exposedPorts")}</h4>
          <div className="ports-list">
            {Object.keys(config.exposed_ports).map((port) => (
              <span key={port} className="port-item">
                {port}
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function LayersView({
  artifact,
  selectedLayer,
  onLayerSelect,
}: {
  artifact: ArtifactResponse;
  selectedLayer: number;
  onLayerSelect: (index: number) => void;
}) {
  const { t } = useTranslation();

  const selectedLayerData = artifact.layers.find(
    (l) => l.index === selectedLayer,
  );

  return (
    <div className="layers-view">
      <div className="layers-left">
        <div className="layers-list-header">
          <h3>{t("artifact.layers")}</h3>
        </div>
        <div className="layers-list">
          {artifact.layers.map((layer) => (
            <div
              key={layer.index}
              className={`layer-item ${selectedLayer === layer.index ? "selected" : ""}`}
              onClick={() => onLayerSelect(layer.index)}
            >
              <div className="layer-index">Layer {layer.index}</div>
              <div className="layer-command" title={layer.command}>
                {layer.command.length > 50
                  ? layer.command.substring(0, 50) + "..."
                  : layer.command}
              </div>
              <div className="layer-size">{layer.size_human}</div>
              <div className="layer-bar">
                <div
                  className="layer-bar-fill"
                  style={{
                    width: `${(layer.size / Math.max(...artifact.layer_sizes)) * 100}%`,
                  }}
                />
              </div>
            </div>
          ))}
        </div>
        <div className="artifact-summary">
          <div className="summary-item">
            <span className="summary-label">{t("artifact.layerCount")}</span>
            <span className="summary-value">{artifact.layer_count}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">{t("artifact.fileCount")}</span>
            <span className="summary-value">
              {artifact.total_file_count ?? "-"}
            </span>
          </div>
          <div className="summary-item">
            <span className="summary-label">{t("artifact.totalSize")}</span>
            <span className="summary-value">{artifact.size_human}</span>
          </div>
        </div>
      </div>

      <div className="layers-right">
        {selectedLayerData ? (
          <div className="layer-details">
            <h3>Layer {selectedLayerData.index}</h3>
            <div className="detail-row">
              <span className="detail-label">{t("artifact.size")}</span>
              <span className="detail-value">
                {selectedLayerData.size_human}
              </span>
            </div>
            <div className="detail-row">
              <span className="detail-label">{t("artifact.command")}</span>
              <span className="detail-value command-full">
                {selectedLayerData.command}
              </span>
            </div>
            <div className="detail-row">
              <span className="detail-label">Digest</span>
              <span className="detail-value digest">
                {selectedLayerData.digest}
              </span>
            </div>
          </div>
        ) : (
          <div className="layer-details-empty">
            Select a layer to view details
          </div>
        )}
      </div>
    </div>
  );
}

function FilesystemView({
  artifact,
  selectedLayer,
  fsMode,
  onFsModeChange,
  fsData,
  expandedPaths,
  filterName,
  filterType,
  onLayerSelect,
  onToggleExpand,
  onFilterNameChange,
  onFilterTypeChange,
}: {
  artifact: ArtifactResponse;
  selectedLayer: number;
  fsMode: "full" | "diff";
  onFsModeChange: (mode: "full" | "diff") => void;
  fsData: FilesystemLayerResponse | null;
  expandedPaths: ExpandedPaths;
  filterName: string;
  filterType: "all" | "file" | "directory";
  onLayerSelect: (index: number) => void;
  onToggleExpand: (path: string) => void;
  onFilterNameChange: (value: string) => void;
  onFilterTypeChange: (value: "all" | "file" | "directory") => void;
}) {
  const { t } = useTranslation();

  const filteredNodes =
    fsData?.nodes.filter((node) => {
      if (
        filterName &&
        !node.name.toLowerCase().includes(filterName.toLowerCase())
      ) {
        return false;
      }
      if (filterType !== "all" && node.type !== filterType) {
        return false;
      }
      return true;
    }) || [];

  return (
    <div className="filesystem-view">
      <div className="fs-left-panel">
        <div className="fs-layer-list-header">
          <h3>{t("artifact.layers")}</h3>
        </div>
        <div className="fs-layer-list">
          {artifact.layers.map((layer) => (
            <div
              key={layer.index}
              className={`fs-layer-item ${selectedLayer === layer.index ? "selected" : ""}`}
              onClick={() => onLayerSelect(layer.index)}
            >
              <div className="fs-layer-index">Layer {layer.index}</div>
              <div className="fs-layer-command" title={layer.command}>
                {layer.command.length > 35
                  ? layer.command.substring(0, 35) + "..."
                  : layer.command}
              </div>
            </div>
          ))}
        </div>
      </div>

      <div className="fs-right-panel">
        <div className="fs-controls">
          <div className="fs-mode-selector">
            <button
              className={`fs-mode-btn ${fsMode === "full" ? "active" : ""}`}
              onClick={() => onFsModeChange("full")}
            >
              {t("artifact.full")}
            </button>
            <button
              className={`fs-mode-btn ${fsMode === "diff" ? "active" : ""}`}
              onClick={() => onFsModeChange("diff")}
            >
              {t("artifact.diff")}
            </button>
          </div>
          <div className="fs-filters">
            <input
              type="text"
              placeholder={t("artifact.filterByName")}
              value={filterName}
              onChange={(e) => onFilterNameChange(e.target.value)}
              className="filter-input"
            />
            <select
              value={filterType}
              onChange={(e) =>
                onFilterTypeChange(
                  e.target.value as "all" | "file" | "directory",
                )
              }
              className="filter-select"
            >
              <option value="all">{t("artifact.filterAll")}</option>
              <option value="file">{t("artifact.filterFiles")}</option>
              <option value="directory">
                {t("artifact.filterDirectories")}
              </option>
            </select>
          </div>
        </div>

        {fsData && (
          <div className="fs-stats">
            <span>
              {t("artifact.files")}: {fsData.total_files}
            </span>
            <span>
              {t("artifact.directories")}: {fsData.total_directories}
            </span>
            <span>
              {t("artifact.size")}: {fsData.total_size?.toLocaleString()}
            </span>
          </div>
        )}

        <div className="fs-table-container">
          {fsData ? (
            <table className="fs-table">
              <thead>
                <tr>
                  <th className="col-icon"></th>
                  <th className="col-name">{t("artifact.name")}</th>
                  <th className="col-mode">{t("artifact.mode")}</th>
                  <th className="col-uidgid">UID:GID</th>
                  <th className="col-size">{t("artifact.size")}</th>
                  <th className="col-change">{t("artifact.change")}</th>
                </tr>
              </thead>
              <tbody>
                <FsTableRows
                  nodes={filteredNodes}
                  depth={0}
                  expandedPaths={expandedPaths}
                  onToggleExpand={onToggleExpand}
                />
              </tbody>
            </table>
          ) : (
            <div className="fs-loading">{t("common.loading")}</div>
          )}
        </div>
      </div>
    </div>
  );
}

function FsTableRows({
  nodes,
  depth,
  expandedPaths,
  onToggleExpand,
}: {
  nodes: FilesystemLayerResponse["nodes"];
  depth: number;
  expandedPaths: ExpandedPaths;
  onToggleExpand: (path: string) => void;
}) {
  if (!nodes || nodes.length === 0) return null;

  return (
    <>
      {nodes.map((node, index) => (
        <FsTableRow
          key={`${node.path}-${index}`}
          node={node}
          depth={depth}
          expandedPaths={expandedPaths}
          onToggleExpand={onToggleExpand}
        />
      ))}
    </>
  );
}

function FsTableRow({
  node,
  depth,
  expandedPaths,
  onToggleExpand,
}: {
  node: FilesystemLayerResponse["nodes"][0];
  depth: number;
  expandedPaths: ExpandedPaths;
  onToggleExpand: (path: string) => void;
}) {
  const isExpanded = expandedPaths[node.path];
  const isDirectory = node.type === "directory";
  const isSymlink = node.type === "symlink";

  const getChangeTypeClass = (changeType: string) => {
    switch (changeType) {
      case "added":
        return "change-added";
      case "modified":
        return "change-modified";
      case "removed":
        return "change-removed";
      default:
        return "";
    }
  };

  const formatMode = (node: FilesystemLayerResponse["nodes"][0]): string => {
    return node.mode_string || node.mode?.toString() || "-";
  };

  const formatUidGid = (uid?: number, gid?: number): string => {
    if (uid === undefined || gid === undefined) return "-";
    return `${uid}:${gid}`;
  };

  const depthPadding = depth * 20;

  return (
    <>
      <tr className={`fs-row ${getChangeTypeClass(node.change_type)}`}>
        <td className="col-icon" style={{ paddingLeft: `${depthPadding}px` }}>
          {isDirectory ? (
            <span
              className="fs-expand-icon"
              onClick={() => onToggleExpand(node.path)}
            >
              {isExpanded ? "▼" : "▶"}
            </span>
          ) : null}
        </td>
        <td className="col-name">
          <span className="fs-icon">
            {isSymlink ? "🔗" : isDirectory ? (isExpanded ? "📂" : "📁") : "📄"}
          </span>
          <span className="fs-name">{node.name}</span>
          {isSymlink && node.linkname && (
            <span className="fs-linkname"> → {node.linkname}</span>
          )}
        </td>
        <td className="col-mode">{formatMode(node)}</td>
        <td className="col-uidgid">{formatUidGid(node.uid, node.gid)}</td>
        <td className="col-size">{node.size_human}</td>
        <td className="col-change">
          <span
            className={`change-badge ${getChangeTypeClass(node.change_type)}`}
          >
            {node.change_type}
          </span>
        </td>
      </tr>
      {isDirectory && isExpanded && node.children && (
        <FsTableRows
          nodes={node.children}
          depth={depth + 1}
          expandedPaths={expandedPaths}
          onToggleExpand={onToggleExpand}
        />
      )}
    </>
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
    if (bytes === 0) return "0 B";
    const k = 1024;
    const sizes = ["B", "KB", "MB", "GB"];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
  };

  return (
    <div className="analytics-view">
      <div className="analytics-section">
        <h3>{t("artifact.layerDistribution")}</h3>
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
                  formatter={(value, _name, props) => {
                    const numValue = typeof value === "number" ? value : 0;
                    const layer = props?.payload;
                    if (!layer) return [`${numValue.toFixed(1)}%`, "Size"];
                    return [
                      `${numValue.toFixed(1)}% (${formatBytes(layer.size)})`,
                      `Layer ${layer.index}: ${layer.command}`,
                    ];
                  }}
                />
              </RadarChart>
            </ResponsiveContainer>
            <div className="radar-legend">
              {layerStats.layers.map((layer) => (
                <div key={layer.index} className="legend-item">
                  <span>
                    Layer {layer.index}: {formatBytes(layer.size)} (
                    {layer.percent.toFixed(1)}%)
                  </span>
                  <span className="legend-command" title={layer.command}>
                    {layer.command.length > 60
                      ? layer.command.substring(0, 60) + "..."
                      : layer.command}
                  </span>
                </div>
              ))}
            </div>
          </div>
        ) : (
          <div className="analytics-loading">{t("common.loading")}</div>
        )}
      </div>

      <div className="analytics-section">
        <h3>{t("artifact.layersUsage")}</h3>
        {layersUsage ? (
          <div className="layers-usage-table-container">
            <table className="layers-usage-table">
              <thead>
                <tr>
                  <th>Layer</th>
                  <th>Size</th>
                  <th>Command</th>
                  {layersUsage.tags.map((tag) => (
                    <th key={tag}>{tag}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {layersUsage.layers.map((layer) => (
                  <tr key={layer.index}>
                    <td className="layer-cell">Layer {layer.index}</td>
                    <td className="size-cell">{formatBytes(layer.size)}</td>
                    <td className="command-cell" title={layer.command}>
                      {layer.command.length > 40
                        ? layer.command.substring(0, 40) + "..."
                        : layer.command}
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
          <div className="analytics-loading">{t("common.loading")}</div>
        )}
      </div>
    </div>
  );
}

