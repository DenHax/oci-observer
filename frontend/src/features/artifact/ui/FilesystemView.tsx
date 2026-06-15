import { useTranslation } from "react-i18next";
import type { ArtifactResponse, FilesystemLayerResponse, LayerStatsResponse } from "../../../shared/api/types";
import { FsTableRows } from "./FsTable";

interface ExpandedPaths {
  [path: string]: boolean;
}

interface FilesystemViewProps {
  artifact: ArtifactResponse;
  selectedLayer: number;
  fsMode: "full" | "diff";
  onFsModeChange: (mode: "full" | "diff") => void;
  fsData: FilesystemLayerResponse | null;
  fsLoading: boolean;
  layerStats?: LayerStatsResponse | null;
  expandedPaths: ExpandedPaths;
  filterName: string;
  filterType: "all" | "file" | "directory";
  filterChangeType: string;
  onLayerSelect: (index: number) => void;
  onToggleExpand: (path: string) => void;
  onFilterNameChange: (value: string) => void;
  onFilterTypeChange: (value: "all" | "file" | "directory") => void;
  onFilterChangeTypeChange: (value: string) => void;
}

function filterTreeNodes(
  nodes: FilesystemLayerResponse["nodes"],
  filterName: string,
  filterType: "all" | "file" | "directory",
  filterChangeType: string,
): FilesystemLayerResponse["nodes"] {
  if (!nodes) return [];

  return nodes
    .filter((node) => {
      const nameMatch = !filterName || node.name.toLowerCase().includes(filterName.toLowerCase());
      const typeMatch = filterType === "all" || node.type === filterType;
      const changeTypeMatch = filterChangeType === "all" || node.change_type === filterChangeType;
      const hasMatchingChildren = node.children && filterTreeNodes(node.children, filterName, filterType, filterChangeType).length > 0;

      return (nameMatch && typeMatch && changeTypeMatch) || hasMatchingChildren;
    })
    .map((node) => ({
      ...node,
      children: node.children ? filterTreeNodes(node.children, filterName, filterType, filterChangeType) : undefined,
    }));
}

export function FilesystemView({
  artifact,
  selectedLayer,
  fsMode,
  onFsModeChange,
  fsData,
  fsLoading,
  layerStats,
  expandedPaths,
  filterName,
  filterType,
  filterChangeType,
  onLayerSelect,
  onToggleExpand,
  onFilterNameChange,
  onFilterTypeChange,
  onFilterChangeTypeChange,
}: FilesystemViewProps) {
  const { t } = useTranslation();

  const filteredNodes = filterTreeNodes(fsData?.nodes || [], filterName, filterType, filterChangeType);

  const statsForLayer = layerStats?.layers.find(l => l.index === selectedLayer);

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
              <div className="fs-layer-index">{t("artifact.layerLabel", { index: layer.index })}</div>
              <div className="fs-layer-command" title={layer.command}>
                {layer.command.length > 35 ? layer.command.substring(0, 35) + "..." : layer.command}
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
              onChange={(e) => onFilterTypeChange(e.target.value as "all" | "file" | "directory")}
              className="filter-select"
            >
              <option value="all">{t("artifact.filterAll")}</option>
              <option value="file">{t("artifact.filterFiles")}</option>
              <option value="directory">{t("artifact.filterDirectories")}</option>
            </select>
            <select
              value={filterChangeType}
              onChange={(e) => onFilterChangeTypeChange(e.target.value)}
              className="filter-select"
            >
              <option value="all">{t("artifact.filterAll")}</option>
              <option value="added">{t("artifact.filterAdded")}</option>
              <option value="modified">{t("artifact.filterModified")}</option>
              <option value="removed">{t("artifact.filterRemoved")}</option>
            </select>
          </div>
        </div>

        {fsData && (
          <div className="fs-stats">
            <span>{t("artifact.files")}: {fsData.total_files}</span>
            <span>{t("artifact.directories")}: {fsData.total_directories}</span>
            <span>{t("artifact.size")}: {fsData.total_size?.toLocaleString()}</span>
          </div>
        )}

        {fsMode === "diff" && statsForLayer?.fs_stats && (
          <div className="fs-layer-diff-summary">
            {statsForLayer.fs_stats.added_files > 0 && (
              <span className="change-badge change-added">+{statsForLayer.fs_stats.added_files}</span>
            )}
            {statsForLayer.fs_stats.modified_files > 0 && (
              <span className="change-badge change-modified">~{statsForLayer.fs_stats.modified_files}</span>
            )}
            {statsForLayer.fs_stats.removed_files > 0 && (
              <span className="change-badge change-removed">-{statsForLayer.fs_stats.removed_files}</span>
            )}
            <span className="fs-diff-label">{t("artifact.changesInLayer")}</span>
          </div>
        )}

        <div className="fs-table-container">
          {fsData ? (
            filteredNodes.length > 0 ? (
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
                    fsMode={fsMode}
                    expandedPaths={expandedPaths}
                    onToggleExpand={onToggleExpand}
                  />
                </tbody>
              </table>
            ) : (
              <div className="fs-no-results">
                {filterName || filterChangeType !== "all"
                  ? t("artifact.noMatchingFiles")
                  : t("artifact.noFiles")}
              </div>
            )
          ) : fsLoading ? (
            <div className="fs-loading">{t("common.loading")}</div>
          ) : (
            <div className="fs-not-ready">{t("errors.fsNotReady")}</div>
          )}
        </div>
      </div>
    </div>
  );
}
