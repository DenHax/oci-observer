import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { ArtifactResponse, LayerStatsResponse } from "../../../shared/api/types";
import { formatBytes } from "../../../shared/lib/format";

interface LayersViewProps {
  artifact: ArtifactResponse;
  layerStats: LayerStatsResponse | null;
  layerStatsLoading: boolean;
  selectedLayer: number;
  onLayerSelect: (index: number) => void;
}

export function LayersView({
  artifact,
  layerStats,
  layerStatsLoading,
  selectedLayer,
  onLayerSelect,
}: LayersViewProps) {
  const { t } = useTranslation();

  const selectedLayerData = artifact.layers.find(l => l.index === selectedLayer);
  const statsForLayer = layerStats?.layers.find(l => l.index === selectedLayer);
  const fileStats = statsForLayer?.file_stats;
  const fsStats = statsForLayer?.fs_stats;
  const topFiles = statsForLayer?.top_files;

  const totalFileCount = artifact.total_file_count ?? layerStats?.layers.reduce(
    (sum, l) => sum + (l.file_stats?.total_files ?? 0), 0
  ) ?? 0;

  const [topFilesSort, setTopFilesSort] = useState<"asc" | "desc">("desc");

  const sortedTopFiles = !topFiles ? [] : [...topFiles].sort((a, b) => {
    return topFilesSort === "desc" ? b.size - a.size : a.size - b.size;
  });

  return (
    <div className="layers-view">
      <div className="layers-left">
        <div className="layers-list-header">
          <h3>{t("artifact.layers")}</h3>
        </div>
        <div className="layers-list">
          {artifact.layers.map((layer) => {
            const ls = layerStats?.layers.find(l => l.index === layer.index);
            const fs = ls?.file_stats;
            return (
              <div
                key={layer.index}
                className={`layer-item ${selectedLayer === layer.index ? "selected" : ""}`}
                onClick={() => onLayerSelect(layer.index)}
              >
                <div className="layer-index">{t("artifact.layerLabel", { index: layer.index })}</div>
                <div className="layer-command" title={layer.command}>
                  {layer.command.length > 50 ? layer.command.substring(0, 50) + "..." : layer.command}
                </div>
                <div className="layer-size">{layer.size_human}</div>
                <div className="layer-bar">
                  <div
                    className="layer-bar-fill"
                    style={{ width: `${(layer.size / Math.max(...artifact.layer_sizes)) * 100}%` }}
                  />
                </div>
                {fs && (fs.added_files > 0 || fs.removed_files > 0 || fs.modified_files > 0) && (
                  <div className="layer-changes">
                    {fs.added_files > 0 && (
                      <span className="change-badge change-added">+{fs.added_files}</span>
                    )}
                    {fs.modified_files > 0 && (
                      <span className="change-badge change-modified">~{fs.modified_files}</span>
                    )}
                    {fs.removed_files > 0 && (
                      <span className="change-badge change-removed">-{fs.removed_files}</span>
                    )}
                  </div>
                )}
                {layerStatsLoading && !layerStats && (
                  <div className="layer-changes-placeholder" />
                )}
              </div>
            );
          })}
        </div>
        <div className="artifact-summary">
          <div className="summary-item">
            <span className="summary-label">{t("artifact.layerCount")}</span>
            <span className="summary-value">{artifact.layer_count}</span>
          </div>
          <div className="summary-item">
            <span className="summary-label">{t("artifact.fileCount")}</span>
            <span className="summary-value">{totalFileCount > 0 ? totalFileCount : "-"}</span>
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
            <h3>{t("artifact.layerLabel", { index: selectedLayerData.index })}</h3>
            <div className="detail-row">
              <span className="detail-label">{t("artifact.size")}</span>
              <span className="detail-value">{selectedLayerData.size_human}</span>
            </div>
            <div className="detail-row">
              <span className="detail-label">{t("artifact.command")}</span>
              <span className="detail-value command-full">{selectedLayerData.command}</span>
            </div>
            <div className="detail-row">
              <span className="detail-label">{t("artifact.digest")}</span>
              <span className="detail-value digest">{selectedLayerData.digest}</span>
            </div>

            {layerStatsLoading && !statsForLayer ? (
              <div className="layer-details-loading">{t("common.loading")}</div>
            ) : (
              <>
                {statsForLayer?.percent != null && (
                  <div className="detail-row">
                    <span className="detail-label">{t("artifact.percentOfTotal")}</span>
                    <span className="detail-value">{statsForLayer.percent.toFixed(1)}%</span>
                  </div>
                )}

                {statsForLayer?.unarchived_fs_size != null && (
                  <div className="detail-row">
                    <span className="detail-label">{t("artifact.uncompressedSize")}</span>
                    <span className="detail-value">{formatBytes(statsForLayer.unarchived_fs_size)}</span>
                  </div>
                )}

                {fileStats && (
                  <div className="file-stats-section">
                    <h4 className="file-stats-title">{t("artifact.fileStats")} (tar)</h4>

                    {(fileStats.added_files > 0 || fileStats.written_bytes > 0) && (
                      <div className="stat-row stat-added">
                        <span className="stat-label">{t("artifact.addedFiles")}</span>
                        <span className="stat-values">
                          <span className="stat-value">
                            {fileStats.added_files} {t("artifact.filesUnit")}
                          </span>
                          <span className="stat-value">{formatBytes(fileStats.written_bytes)}</span>
                        </span>
                      </div>
                    )}

                    {(fileStats.modified_files > 0 || fileStats.overwritten_bytes > 0) && (
                      <div className="stat-row stat-modified">
                        <span className="stat-label">{t("artifact.modifiedFiles")}</span>
                        <span className="stat-values">
                          <span className="stat-value">
                            {fileStats.modified_files} {t("artifact.filesUnit")}
                          </span>
                          <span className="stat-value">{formatBytes(fileStats.overwritten_bytes)}</span>
                        </span>
                      </div>
                    )}

                    {(fileStats.removed_files > 0 || fileStats.deleted_bytes > 0) && (
                      <div className="stat-row stat-removed">
                        <span className="stat-label">{t("artifact.removedFiles")}</span>
                        <span className="stat-values">
                          <span className="stat-value">
                            {fileStats.removed_files} {t("artifact.filesUnit")}
                          </span>
                          <span className="stat-value">{formatBytes(fileStats.deleted_bytes)}</span>
                        </span>
                      </div>
                    )}

                    <div className="stat-row stat-total">
                      <span className="stat-label">{t("artifact.total")}</span>
                      <span className="stat-values">
                        <span className="stat-value">
                          {fileStats.total_files} {t("artifact.filesUnit")}
                        </span>
                      </span>
                    </div>
                  </div>
                )}

                {fsStats && (
                  <div className="file-stats-section">
                    <h4 className="file-stats-title">{t("artifact.fileStatsFS")}</h4>

                    {(fsStats.added_files > 0 || fsStats.written_bytes > 0) && (
                      <div className="stat-row stat-added">
                        <span className="stat-label">{t("artifact.addedFiles")}</span>
                        <span className="stat-values">
                          <span className="stat-value">
                            {fsStats.added_files} {t("artifact.filesUnit")}
                          </span>
                          <span className="stat-value">{formatBytes(fsStats.written_bytes)}</span>
                        </span>
                      </div>
                    )}

                    {(fsStats.modified_files > 0 || fsStats.overwritten_bytes > 0) && (
                      <div className="stat-row stat-modified">
                        <span className="stat-label">{t("artifact.modifiedFiles")}</span>
                        <span className="stat-values">
                          <span className="stat-value">
                            {fsStats.modified_files} {t("artifact.filesUnit")}
                          </span>
                          <span className="stat-value">{formatBytes(fsStats.overwritten_bytes)}</span>
                        </span>
                      </div>
                    )}

                    {(fsStats.removed_files > 0 || fsStats.deleted_bytes > 0) && (
                      <div className="stat-row stat-removed">
                        <span className="stat-label">{t("artifact.removedFiles")}</span>
                        <span className="stat-values">
                          <span className="stat-value">
                            {fsStats.removed_files} {t("artifact.filesUnit")}
                          </span>
                          <span className="stat-value">{formatBytes(fsStats.deleted_bytes)}</span>
                        </span>
                      </div>
                    )}

                    <div className="stat-row stat-total">
                      <span className="stat-label">{t("artifact.total")}</span>
                      <span className="stat-values">
                        <span className="stat-value">
                          {fsStats.total_files} {t("artifact.filesUnit")}
                        </span>
                      </span>
                    </div>
                  </div>
                )}

                {topFiles && topFiles.length > 0 && (
                  <div className="file-stats-section">
                    <h4 className="file-stats-title">{t("artifact.topFiles")}</h4>
                    <table className="top-files-table">
                      <thead>
                        <tr>
                          <th>#</th>
                          <th>{t("artifact.name")}</th>
                          <th
                            className="sortable-th"
                            onClick={() => setTopFilesSort(topFilesSort === "desc" ? "asc" : "desc")}
                          >
                            {t("artifact.size")} {topFilesSort === "desc" ? "▼" : "▲"}
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        {sortedTopFiles.map((entry, i) => (
                          <tr key={i}>
                            <td className="top-file-rank">#{entry.rank ?? i + 1}</td>
                            <td className="top-file-path">{entry.path}</td>
                            <td className="top-file-size">{entry.size_human}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}

                {layerStats?.total_size_human && (
                  <div className="detail-row total-size-row">
                    <span className="detail-label">{t("artifact.totalCompressedSize")}</span>
                    <span className="detail-value">{layerStats.total_size_human}</span>
                  </div>
                )}
              </>
            )}
          </div>
        ) : (
          <div className="layer-details-empty">{t("artifact.selectLayer")}</div>
        )}
      </div>
    </div>
  );
}
