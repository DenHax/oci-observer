import { useState, useEffect, useCallback } from "react";
import { useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../../../shared/api/client";
import type { ArtifactResponse, FilesystemLayerResponse, LayerStatsResponse, LayersUsageResponse } from "../../../shared/api/types";
import "./ArtifactPage.css";

import { ArtifactHeader } from "./ArtifactHeader";
import { LayersView } from "./LayersView";
import { FilesystemView } from "./FilesystemView";
import { AnalyticsView } from "./AnalyticsView";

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
  const [layersUsage, setLayersUsage] = useState<LayersUsageResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedLayer, setSelectedLayer] = useState<number>(1);
  const [fsMode, setFsMode] = useState<"full" | "diff">("full");
  const [expandedPaths, setExpandedPaths] = useState<ExpandedPaths>({});
  const [filterName, setFilterName] = useState("");
  const [filterType, setFilterType] = useState<"all" | "file" | "directory">("all");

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

  const loadFs = useCallback(async (layer: number) => {
    if (!decodedRepo || !decodedTag) return;
    try {
      const filter = filterName || undefined;
      const type = filterType === "all" ? undefined : filterType;
      const data = await api.artifact.getFs(decodedRepo, decodedTag, layer, filter, type, fsMode, 1, 100);
      setFsData(data);
    } catch (err) {
      console.error("Failed to load filesystem:", err);
    }
  }, [decodedRepo, decodedTag, filterName, filterType, fsMode]);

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
      loadLayersUsage();
    }
  }, [activeTab, loadLayersUsage]);

  useEffect(() => {
    if (activeTab === "layers" || activeTab === "analytics") {
      loadLayerStats();
    }
  }, [activeTab, loadLayerStats]);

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
            layerStats={layerStats}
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
          <AnalyticsView
            layerStats={layerStats}
            layersUsage={layersUsage}
          />
        )}
      </div>
    </div>
  );
}