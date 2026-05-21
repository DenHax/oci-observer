import { useTranslation } from "react-i18next";
import type { ArtifactResponse, LayerStatsResponse } from "../../../shared/api/types";
import { formatBytes } from "../../../shared/lib/format";

interface LayersViewProps {
  artifact: ArtifactResponse;
  layerStats: LayerStatsResponse | null;
  selectedLayer: number;
  onLayerSelect: (index: number) => void;
}

export function LayersView({
  artifact,
  layerStats,
  selectedLayer,
  onLayerSelect,
}: LayersViewProps) {
  const { t } = useTranslation();

  const selectedLayerData = artifact.layers.find(l => l.index === selectedLayer);
  const statsForLayer = layerStats?.layers.find(l => l.index === selectedLayer);
  const fileStats = statsForLayer?.file_stats;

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
                <div className="layer-index">Layer {layer.index}</div>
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
            <span className="summary-value">{artifact.total_file_count ?? "-"}</span>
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
              <span className="detail-value">{selectedLayerData.size_human}</span>
            </div>
            <div className="detail-row">
              <span className="detail-label">{t("artifact.command")}</span>
              <span className="detail-value command-full">{selectedLayerData.command}</span>
            </div>
            <div className="detail-row">
              <span className="detail-label">Digest</span>
              <span className="detail-value digest">{selectedLayerData.digest}</span>
            </div>

            {fileStats && (
              <div className="file-stats-section">
                <h4 className="file-stats-title">{t("artifact.fileStats")}</h4>

                {(fileStats.added_files > 0 || fileStats.written_bytes > 0) && (
                  <div className="stat-row stat-added">
                    <span className="stat-label">{t("artifact.addedFiles")}</span>
                    <span className="stat-values">
                      <span className="stat-value">
                        {fileStats.added_files} {t("artifact.files")}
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
                        {fileStats.modified_files} {t("artifact.files")}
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
                        {fileStats.removed_files} {t("artifact.files")}
                      </span>
                      <span className="stat-value">{formatBytes(fileStats.deleted_bytes)}</span>
                    </span>
                  </div>
                )}

                <div className="stat-row stat-total">
                  <span className="stat-label">{t("artifact.total")}</span>
                  <span className="stat-values">
                    <span className="stat-value">
                      {fileStats.total_files} {t("artifact.files")}
                    </span>
                  </span>
                </div>
              </div>
            )}
          </div>
        ) : (
          <div className="layer-details-empty">{t("artifact.selectLayer")}</div>
        )}
      </div>
    </div>
  );
}
