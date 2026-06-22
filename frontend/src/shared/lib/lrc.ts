import type { LayersUsageResponse } from "../api/types";

export interface LrcResult {
  reuseCoefficient: number;
  storageSavingsBytes: number;
  uniqueLayerCount: number;
}

export function computeLrc(usage: LayersUsageResponse): LrcResult {
  const totalTags = usage.tags.length;
  if (totalTags === 0 || usage.layers.length === 0) {
    return {
      reuseCoefficient: 0,
      storageSavingsBytes: 0,
      uniqueLayerCount: usage.layers.length,
    };
  }

  let totalCoverage = 0;
  let totalSavings = 0;

  for (const layer of usage.layers) {
    const usedCount = layer.used_by.length;
    const coverage = totalTags > 0 ? usedCount / totalTags : 0;
    totalCoverage += coverage;
    totalSavings += layer.size * Math.max(0, usedCount - 1);
  }

  return {
    reuseCoefficient: totalCoverage / usage.layers.length,
    storageSavingsBytes: totalSavings,
    uniqueLayerCount: usage.layers.length,
  };
}

export function getLrcColorClass(coeff: number): string {
  if (coeff >= 0.5) return "lrc-high";
  if (coeff >= 0.2) return "lrc-moderate";
  return "lrc-low";
}
