import { useState, useEffect, useCallback, useRef } from "react";
import { useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../../../shared/api/client";
import { getErrorMessage } from "../../../shared/lib/errors";
import type { ArtifactResponse, FilesystemLayerResponse, LayerStatsResponse, LayersUsageResponse, TagInfo } from "../../../shared/api/types";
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
  const [layerStatsLoading, setLayerStatsLoading] = useState(false);
  const [layerStatsError, setLayerStatsError] = useState<string | null>(null);
  const [layersUsageLoading, setLayersUsageLoading] = useState(false);
  const [layersUsageError, setLayersUsageError] = useState<string | null>(null);
  const [tagsData, setTagsData] = useState<TagInfo[] | null>(null);
  const [fsLoading, setFsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [selectedLayer, setSelectedLayer] = useState<number>(1);
  const [fsMode, setFsMode] = useState<"full" | "diff">("full");
  const [expandedPaths, setExpandedPaths] = useState<ExpandedPaths>({});
  const [filterName, setFilterName] = useState("");
  const [filterType, setFilterType] = useState<"all" | "file" | "directory">("all");
  const [filterChangeType, setFilterChangeType] = useState("all");

  const decodedRepo = repoPath ? decodeURIComponent(repoPath) : "";
  const decodedTag = tag ? decodeURIComponent(tag) : "";

  const fsAbortRef = useRef<AbortController | null>(null);
  const layerStatsAbortRef = useRef<AbortController | null>(null);

  const loadArtifact = useCallback(async () => {
    if (!decodedRepo || !decodedTag) return;
    setLoading(true);
    setError(null);
    try {
      const data = await api.artifact.get(decodedRepo, decodedTag);
      setArtifact(data);
    } catch (err) {
      setError(getErrorMessage(t, err));
    } finally {
      setLoading(false);
    }
  }, [decodedRepo, decodedTag, t]);

  const loadFs = useCallback(async (layer: number) => {
    if (!decodedRepo || !decodedTag) return;
    fsAbortRef.current?.abort();
    const controller = new AbortController();
    fsAbortRef.current = controller;
    setFsLoading(true);
    try {
      const filter = filterName || undefined;
      const type = filterType === "all" ? undefined : filterType;
      const changeType = filterChangeType === "all" ? undefined : filterChangeType;
      const data = await api.artifact.getFs(decodedRepo, decodedTag, layer, filter, type, fsMode, 1, 30, controller.signal, changeType);
      setFsData(data);
    } catch (err) {
      if ((err as Error)?.name === "AbortError") return;
      console.error("Failed to load filesystem:", err);
    } finally {
      setFsLoading(false);
    }
  }, [decodedRepo, decodedTag, filterName, filterType, filterChangeType, fsMode]);

  const loadLayerStats = useCallback(async () => {
    if (!decodedRepo || !decodedTag) return;
    layerStatsAbortRef.current?.abort();
    const controller = new AbortController();
    layerStatsAbortRef.current = controller;
    setLayerStatsLoading(true);
    setLayerStatsError(null);
    try {
      const data = await api.artifact.getLayerStats(decodedRepo, decodedTag, controller.signal);
      setLayerStats(data);
    } catch (err) {
      if ((err as Error)?.name === "AbortError") return;
      setLayerStatsError(getErrorMessage(t, err));
      console.error("Failed to load layer stats:", err);
    } finally {
      setLayerStatsLoading(false);
    }
  }, [decodedRepo, decodedTag, t]);

  const loadLayersUsage = useCallback(async () => {
    if (!decodedRepo) return;
    setLayersUsageLoading(true);
    setLayersUsageError(null);
    try {
      const data = await api.artifact.getLayersUsage(decodedRepo);
      setLayersUsage(data);
    } catch (err) {
      setLayersUsageError(getErrorMessage(t, err));
      console.error("Failed to load layers usage:", err);
    } finally {
      setLayersUsageLoading(false);
    }
  }, [decodedRepo, t]);

  const loadTags = useCallback(async () => {
    if (!decodedRepo) return;
    try {
      const data = await api.artifact.getTags(decodedRepo);
      setTagsData(Array.isArray(data.tags) ? data.tags : []);
    } catch (err) {
      console.error("Failed to load tags:", err);
    }
  }, [decodedRepo]);

  useEffect(() => {
    loadArtifact();
    loadLayerStats();
    loadTags();
  }, [loadArtifact, loadLayerStats, loadTags]);

  useEffect(() => {
    if (activeTab !== "filesystem") return;
    const timer = setTimeout(() => loadFs(selectedLayer), 300);
    return () => clearTimeout(timer);
  }, [activeTab, selectedLayer, fsMode, filterName, filterType, filterChangeType, loadFs]);

  useEffect(() => {
    if (activeTab === "analytics") {
      loadLayersUsage();
    } else {
      setLayersUsage(null);
      setLayersUsageLoading(false);
      setLayersUsageError(null);
    }
  }, [activeTab, loadLayersUsage]);

  useEffect(() => {
    return () => {
      fsAbortRef.current?.abort();
      layerStatsAbortRef.current?.abort();
    };
  }, []);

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
        tags={tagsData}
        layersUsage={layersUsage}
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
            layerStatsLoading={layerStatsLoading}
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
            fsLoading={fsLoading}
            layerStats={layerStats}
            expandedPaths={expandedPaths}
            filterName={filterName}
            filterType={filterType}
            filterChangeType={filterChangeType}
            onLayerSelect={handleLayerSelect}
            onToggleExpand={toggleExpand}
            onFilterNameChange={setFilterName}
            onFilterTypeChange={setFilterType}
            onFilterChangeTypeChange={setFilterChangeType}
          />
        )}
        {activeTab === "analytics" && artifact && (
          <AnalyticsView
            layerStats={layerStats}
            layerStatsLoading={layerStatsLoading}
            layerStatsError={layerStatsError}
            layersUsage={layersUsage}
            layersUsageLoading={layersUsageLoading}
            layersUsageError={layersUsageError}
            decodedRepo={decodedRepo}
            decodedTag={decodedTag}
            onRetryLayerStats={loadLayerStats}
            onRetryLayersUsage={loadLayersUsage}
          />
        )}
      </div>
    </div>
  );
}
