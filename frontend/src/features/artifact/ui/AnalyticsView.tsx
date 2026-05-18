import { useTranslation } from "react-i18next";
import { Radar, RadarChart, PolarGrid, PolarAngleAxis, ResponsiveContainer, Tooltip } from "recharts";
import type { LayerStatsResponse, LayersUsageResponse } from "../../../shared/api/types";

interface AnalyticsViewProps {
  layerStats: LayerStatsResponse | null;
  layersUsage: LayersUsageResponse | null;
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
};

export function AnalyticsView({ layerStats, layersUsage }: AnalyticsViewProps) {
  const { t } = useTranslation();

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
                  <span>Layer {layer.index}: {formatBytes(layer.size)} ({layer.percent.toFixed(1)}%)</span>
                  <span className="legend-command" title={layer.command}>
                    {layer.command.length > 60 ? layer.command.substring(0, 60) + "..." : layer.command}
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
                      {layer.command.length > 40 ? layer.command.substring(0, 40) + "..." : layer.command}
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