import type { LayersUsageResponse, LayerUsageItem } from "../api/types";

export interface LrcResult {
  reuseCoefficient: number;
  storageSavingsBytes: number;
  uniqueLayerCount: number;
  topSharedLayer: LayerUsageItem | null;
}

export function computeLrc(usage: LayersUsageResponse): LrcResult {
  const totalTags = usage.tags.length;
  if (totalTags === 0 || usage.layers.length === 0) {
    return {
      reuseCoefficient: 0,
      storageSavingsBytes: 0,
      uniqueLayerCount: usage.layers.length,
      topSharedLayer: null,
    };
  }

  let totalCoverage = 0;
  let totalSavings = 0;
  let topLayer: LayerUsageItem | null = null;
  let maxUsedBy = 0;

  for (const layer of usage.layers) {
    const usedCount = layer.used_by.length;
    const coverage = totalTags > 0 ? usedCount / totalTags : 0;
    totalCoverage += coverage;
    totalSavings += layer.size * Math.max(0, usedCount - 1);

    if (usedCount > maxUsedBy) {
      maxUsedBy = usedCount;
      topLayer = layer;
    }
  }

  return {
    reuseCoefficient: totalCoverage / usage.layers.length,
    storageSavingsBytes: totalSavings,
    uniqueLayerCount: usage.layers.length,
    topSharedLayer: topLayer,
  };
}

export function getLrcColorClass(coeff: number): string {
  if (coeff >= 0.5) return "lrc-high";
  if (coeff >= 0.2) return "lrc-moderate";
  return "lrc-low";
}

export function getLrcLabel(coeff: number): string {
  if (coeff >= 0.5) return "High reuse";
  if (coeff >= 0.2) return "Moderate reuse";
  return "Low reuse";
}
