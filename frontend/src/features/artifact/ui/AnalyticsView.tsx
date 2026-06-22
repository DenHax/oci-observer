import { useState, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { PieChart, Pie, Cell, ResponsiveContainer, Tooltip } from "recharts";
import type { LayerStatsResponse, LayersUsageResponse, LayerUsageItem } from "../../../shared/api/types";
import { formatBytes } from "../../../shared/lib/format";
import { computeLrc, getLrcColorClass, getLrcLabel } from "../../../shared/lib/lrc";
import { AccordionSection } from "./AccordionSection";
import { ApiError } from "../../../shared/api/client";
import { getErrorMessage } from "../../../shared/lib/errors";

const PIE_COLORS = [
  "#1e40af", "#2563eb", "#3b82f6", "#60a5fa", "#93c5fd",
  "#bfdbfe", "#1d4ed8", "#1e3a8a", "#2e5090", "#3b6bc0",
  "#4a8de0", "#5ba0f5", "#7ab4ff", "#9ac7ff", "#b8d9ff",
];

interface AnalyticsViewProps {
  layerStats: LayerStatsResponse | null;
  layerStatsLoading: boolean;
  layerStatsError: string | null;
  layersUsage: LayersUsageResponse | null;
  layersUsageLoading: boolean;
  layersUsageError: string | null;
  onRetryLayerStats: () => void;
  onRetryLayersUsage: () => void;
}

export function AnalyticsView({
  layerStats,
  layerStatsLoading,
  layerStatsError,
  layersUsage,
  layersUsageLoading,
  layersUsageError,
  onRetryLayerStats,
  onRetryLayersUsage,
}: AnalyticsViewProps) {
  const { t } = useTranslation();
  const [sortColumn, setSortColumn] = useState<string>("size");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const [legendOpen, setLegendOpen] = useState(false);
  const [legendSortColumn, setLegendSortColumn] = useState<string>("index");
  const [legendSortDir, setLegendSortDir] = useState<"asc" | "desc">("asc");

  const handleSort = (column: string) => {
    if (sortColumn === column) {
      setSortDirection((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setSortColumn(column);
      if (column === "size") {
        setSortDirection("desc");
      } else {
        setSortDirection("asc");
      }
    }
  };

  const handleLegendSort = (column: string) => {
    if (legendSortColumn === column) {
      setLegendSortDir((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setLegendSortColumn(column);
      setLegendSortDir(column === "size" || column === "percent" ? "desc" : "asc");
    }
  };

  const sortedLayers = useMemo(() => {
    if (!layersUsage) return [];
    const sorted = [...layersUsage.layers];
    sorted.sort((a, b) => {
      const mul = sortDirection === "asc" ? 1 : -1;
      if (sortColumn === "size") return (a.size - b.size) * mul;
      if (sortColumn === "index") return (a.index - b.index) * mul;
      if (sortColumn === "coverage") return (a.coverage - b.coverage) * mul;
      const aUsed = a.used_by.includes(sortColumn) ? 1 : 0;
      const bUsed = b.used_by.includes(sortColumn) ? 1 : 0;
      return (bUsed - aUsed) * mul;
    });
    return sorted;
  }, [layersUsage, sortColumn, sortDirection]);

  const sortedLegendLayers = useMemo(() => {
    if (!layerStats) return [];
    const sorted = [...layerStats.layers];
    sorted.sort((a, b) => {
      const mul = legendSortDir === "asc" ? 1 : -1;
      if (legendSortColumn === "index") return (a.index - b.index) * mul;
      if (legendSortColumn === "size") return (a.size - b.size) * mul;
      if (legendSortColumn === "percent") return (a.percent - b.percent) * mul;
      return 0;
    });
    return sorted;
  }, [layerStats, legendSortColumn, legendSortDir]);

  const computedLrc = useMemo(() => {
    if (!layersUsage) return null;
    return computeLrc(layersUsage);
  }, [layersUsage]);

  const renderLayerStatsError = () => {
    if (!layerStatsError) return null;
    return (
      <div className="analytics-error">
        <span>{getErrorMessage(t, new ApiError(null, 0, layerStatsError))}</span>
        <button className="retry-btn" onClick={onRetryLayerStats}>
          {t("common.retry")}
        </button>
      </div>
    );
  };

  return (
    <div className="analytics-view">
      {layersUsage && computedLrc && (
        <div className="analytics-section">
          <LrcCard layersUsage={layersUsage} lrc={computedLrc} />
        </div>
      )}

      <div className="analytics-section">
        <h3>{t("artifact.layerDistribution")}</h3>
        {layerStats ? (
          <div className="pie-chart-container">
            <ResponsiveContainer width="100%" height={350}>
              <PieChart>
                <Pie
                  data={layerStats.layers}
                  dataKey="percent"
                  nameKey="index"
                  cx="50%"
                  cy="50%"
                  outerRadius={120}
                  innerRadius={50}
                  paddingAngle={2}
                >
                  {layerStats.layers.map((_entry, index) => (
                    <Cell key={index} fill={PIE_COLORS[index % PIE_COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip
                  formatter={(value, _name, props) => {
                    const numValue = typeof value === "number" ? value : 0;
                    const layer = props?.payload;
                    if (!layer) return [`${numValue.toFixed(1)}%`, t("artifact.size")];
                    return [
                      `${numValue.toFixed(1)}% (${formatBytes(layer.size)})`,
                      `${t("artifact.layerLabel", { index: layer.index })}: ${layer.command}`,
                    ];
                  }}
                />
              </PieChart>
            </ResponsiveContainer>
            <AccordionSection
              title={legendOpen
                ? t("common.noData")
                : `${t("artifact.layers")} (${layerStats.layers.length})`}
              isOpen={legendOpen}
              onToggle={() => setLegendOpen((v) => !v)}
            >
              <table className="pie-legend-table">
                <thead>
                  <tr>
                    <th
                      className={`sortable-th ${legendSortColumn === "index" ? "active" : ""}`}
                      onClick={() => handleLegendSort("index")}
                    >
                      # {legendSortColumn === "index" && <span className="sort-arrow">{legendSortDir === "asc" ? "▲" : "▼"}</span>}
                    </th>
                    <th
                      className={`sortable-th ${legendSortColumn === "size" ? "active" : ""}`}
                      onClick={() => handleLegendSort("size")}
                    >
                      {t("artifact.size")} {legendSortColumn === "size" && <span className="sort-arrow">{legendSortDir === "asc" ? "▲" : "▼"}</span>}
                    </th>
                    <th
                      className={`sortable-th ${legendSortColumn === "percent" ? "active" : ""}`}
                      onClick={() => handleLegendSort("percent")}
                    >
                      % {legendSortColumn === "percent" && <span className="sort-arrow">{legendSortDir === "asc" ? "▲" : "▼"}</span>}
                    </th>
                    <th>{t("artifact.command")}</th>
                  </tr>
                </thead>
                <tbody>
                  {sortedLegendLayers.map((layer) => (
                    <tr key={layer.index}>
                      <td>
                        <span
                          className="legend-color"
                          style={{ backgroundColor: PIE_COLORS[layer.index % PIE_COLORS.length] }}
                        />
                        <span>{t("artifact.layerLabel", { index: layer.index })}</span>
                      </td>
                      <td>{formatBytes(layer.size)}</td>
                      <td>{layer.percent.toFixed(1)}%</td>
                      <td className="legend-command" title={layer.command}>
                        {layer.command.length > 60 ? layer.command.substring(0, 60) + "..." : layer.command}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </AccordionSection>
          </div>
        ) : layerStatsError ? (
          renderLayerStatsError()
        ) : layerStatsLoading ? (
          <div className="analytics-loading">{t("common.loading")}</div>
        ) : (
          <div className="analytics-loading">{t("errors.analyticsNotReady")}</div>
        )}
      </div>

      <div className="analytics-section">
        <h3>{t("artifact.layersUsage")}</h3>
        {layersUsage ? (
          <div className="layers-usage-table-container">
            <table className="layers-usage-table">
              <thead>
                <tr>
                  <th
                    className={`sortable-th ${sortColumn === "index" ? "active" : ""}`}
                    onClick={() => handleSort("index")}
                  >
                    {t("artifact.layers")} {sortColumn === "index" && <span className="sort-arrow">{sortDirection === "asc" ? "▲" : "▼"}</span>}
                  </th>
                  <th
                    className={`sortable-th ${sortColumn === "size" ? "active" : ""}`}
                    onClick={() => handleSort("size")}
                  >
                    {t("artifact.size")} {sortColumn === "size" && <span className="sort-arrow">{sortDirection === "asc" ? "▲" : "▼"}</span>}
                  </th>
                  <th>{t("artifact.command")}</th>
                  <th
                    className={`sortable-th ${sortColumn === "coverage" ? "active" : ""}`}
                    onClick={() => handleSort("coverage")}
                  >
                    Coverage
                    {sortColumn === "coverage" && <span className="sort-arrow">{sortDirection === "asc" ? "▲" : "▼"}</span>}
                  </th>
                  {layersUsage.tags.map((tag) => (
                    <th
                      key={tag}
                      className={`sortable-th ${sortColumn === tag ? "active" : ""}`}
                      onClick={() => handleSort(tag)}
                    >
                      {tag}
                      {sortColumn === tag && <span className="sort-arrow">{sortDirection === "asc" ? "▲" : "▼"}</span>}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {sortedLayers.map((layer) => (
                  <tr key={layer.index}>
                    <td className="layer-cell">{t("artifact.layerLabel", { index: layer.index })}</td>
                    <td className="size-cell">{formatBytes(layer.size)}</td>
                    <td className="command-cell" title={layer.command}>
                      {layer.command.length > 40 ? layer.command.substring(0, 40) + "..." : layer.command}
                    </td>
                    <td className="coverage-cell">
                      <CoverageBadge layer={layer} totalTags={layersUsage.tags.length} />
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
        ) : layersUsageError ? (
          <div className="analytics-error">
            <span>{getErrorMessage(t, new ApiError(null, 0, layersUsageError))}</span>
            <button className="retry-btn" onClick={onRetryLayersUsage}>
              {t("common.retry")}
            </button>
          </div>
        ) : layersUsageLoading ? (
          <div className="analytics-loading">{t("common.loading")}</div>
        ) : null}
      </div>
    </div>
  );
}

function LrcCard({ layersUsage, lrc }: { layersUsage: LayersUsageResponse; lrc: { reuseCoefficient: number; storageSavingsBytes: number; uniqueLayerCount: number; topSharedLayer: LayerUsageItem | null } }) {
  const { t } = useTranslation();
  const pct = Math.round(lrc.reuseCoefficient * 100);
  const colorClass = getLrcColorClass(lrc.reuseCoefficient);
  const label = getLrcLabel(lrc.reuseCoefficient);

  return (
    <div className="lrc-card">
      <h3 className="analytics-section-title">Layer Reuse Analysis</h3>
      <div className="lrc-stats-grid">
        <div className="lrc-stat-block">
          <div className="lrc-stat-label">Reuse Coefficient</div>
          <div className="lrc-main-row">
            <span className={`lrc-badge ${colorClass}`}>{lrc.reuseCoefficient.toFixed(2)}</span>
            <div className="lrc-progress-bar">
              <div className={`lrc-progress-fill ${colorClass}`} style={{ width: `${pct}%` }} />
            </div>
          </div>
          <div className={`lrc-label-text ${colorClass}`}>{label}</div>
        </div>
        <div className="lrc-stat-block">
          <div className="lrc-stat-label">Storage Savings</div>
          <div className="lrc-stat-value">{formatBytes(lrc.storageSavingsBytes)}</div>
        </div>
        <div className="lrc-stat-block">
          <div className="lrc-stat-label">Layers</div>
          <div className="lrc-stat-value">{layersUsage.layers.length} total / {lrc.uniqueLayerCount} unique</div>
        </div>
        <div className="lrc-stat-block">
          <div className="lrc-stat-label">Top Shared Layer</div>
          <div className="lrc-stat-value">
            {lrc.topSharedLayer ? (
              <span title={lrc.topSharedLayer.digest}>
                {lrc.topSharedLayer.digest.substring(0, 12)}… ({t("artifact.usedBy", { count: lrc.topSharedLayer.used_by.length })})
              </span>
            ) : (
              <span className="no-tags">-</span>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function CoverageBadge({ layer, totalTags }: { layer: LayerUsageItem; totalTags: number }) {
  const pct = Math.round(layer.coverage * 100);
  const colorClass = getLrcColorClass(layer.coverage);
  return (
    <div className="coverage-badge" title={`Used by ${layer.used_by.length} of ${totalTags} tags (${pct}%)`}>
      <div className="coverage-bar-wrap">
        <div className={`coverage-bar ${colorClass}`} style={{ width: `${pct}%` }} />
      </div>
      <span className="coverage-value">{pct}%</span>
    </div>
  );
}
