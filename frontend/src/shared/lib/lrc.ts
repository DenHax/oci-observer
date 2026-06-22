import type { LayersUsageResponse } from "../api/types";

export interface LrcResult {
  reuseCoefficient: number;
  storageSavingsBytes: number;
  uniqueLayerCount: number;
}

export function computeLrc(usage: LayersUsageResponse): LrcResult {
  return {
    reuseCoefficient: usage.reuse_coefficient,
    storageSavingsBytes: usage.storage_savings_bytes,
    uniqueLayerCount: usage.layers.length,
  };
}

export function getLrcColorClass(coeff: number): string {
  if (coeff >= 0.5) return "lrc-high";
  if (coeff >= 0.2) return "lrc-moderate";
  return "lrc-low";
}
