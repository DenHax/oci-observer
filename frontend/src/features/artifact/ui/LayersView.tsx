import { useTranslation } from "react-i18next";
import type { ArtifactResponse } from "../../../shared/api/types";

interface LayersViewProps {
  artifact: ArtifactResponse;
  selectedLayer: number;
  onLayerSelect: (index: number) => void;
}

export function LayersView({
  artifact,
  selectedLayer,
  onLayerSelect,
}: LayersViewProps) {
  const { t } = useTranslation();

  const selectedLayerData = artifact.layers.find(l => l.index === selectedLayer);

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
                {layer.command.length > 50 ? layer.command.substring(0, 50) + "..." : layer.command}
              </div>
              <div className="layer-size">{layer.size_human}</div>
              <div className="layer-bar">
                <div
                  className="layer-bar-fill"
                  style={{ width: `${(layer.size / Math.max(...artifact.layer_sizes)) * 100}%` }}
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
          </div>
        ) : (
          <div className="layer-details-empty">Select a layer to view details</div>
        )}
      </div>
    </div>
  );
}