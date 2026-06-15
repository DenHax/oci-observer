import { useState, useEffect, useCallback, useRef } from "react";
import { useParams, Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { api } from "../../../shared/api/client";
import { getErrorMessage } from "../../../shared/lib/errors";
import type { ArtifactResponse, FilesystemLayerResponse, LayerStatsResponse, LayersUsageResponse, TagsResponse } from "../../../shared/api/types";
import "./ArtifactPage.css";

import { ArtifactHeader } from "./ArtifactHeader";
import { LayersView } from "./LayersView";
import { FilesystemView } from "./FilesystemView";
import { AnalyticsView } from "./AnalyticsView";

type TabType = "layers" | "filesystem" | "analytics" | "tags";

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
  const [tags, setTags] = useState<TagsResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [layerStatsLoading, setLayerStatsLoading] = useState(false);
  const [layerStatsError, setLayerStatsError] = useState<string | null>(null);
  const [layersUsageLoading, setLayersUsageLoading] = useState(false);
  const [layersUsageError, setLayersUsageError] = useState<string | null>(null);
  const [tagsLoading, setTagsLoading] = useState(false);
  const [tagsError, setTagsError] = useState<string | null>(null);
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
    setTagsLoading(true);
    setTagsError(null);
    try {
      const data = await api.artifact.getTags(decodedRepo);
      setTags(data);
    } catch (err) {
      setTagsError(getErrorMessage(t, err));
      console.error("Failed to load tags:", err);
    } finally {
      setTagsLoading(false);
    }
  }, [decodedRepo, t]);

  useEffect(() => {
    loadArtifact();
    loadLayerStats();
  }, [loadArtifact, loadLayerStats]);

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
    if (activeTab === "tags") {
      loadTags();
    } else {
      setTags(null);
      setTagsLoading(false);
      setTagsError(null);
    }
  }, [activeTab, loadTags]);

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

  const [tagsSortField, setTagsSortField] = useState<"name" | "size">("name");
  const [tagsSortDir, setTagsSortDir] = useState<"asc" | "desc">("asc");

  const handleTagsSort = (field: "name" | "size") => {
    if (tagsSortField === field) {
      setTagsSortDir((prev) => (prev === "asc" ? "desc" : "asc"));
    } else {
      setTagsSortField(field);
      setTagsSortDir("asc");
    }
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
        <button
          className={`tab-button ${activeTab === "tags" ? "active" : ""}`}
          onClick={() => setActiveTab("tags")}
        >
          {t("artifact.tags")}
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
        {activeTab === "analytics" && (
          <AnalyticsView
            layerStats={layerStats}
            layerStatsLoading={layerStatsLoading}
            layerStatsError={layerStatsError}
            layersUsage={layersUsage}
            layersUsageLoading={layersUsageLoading}
            layersUsageError={layersUsageError}
            onRetryLayerStats={loadLayerStats}
            onRetryLayersUsage={loadLayersUsage}
          />
        )}
        {activeTab === "tags" && (
          <div className="tags-view">
            {tagsLoading ? (
              <div className="tags-loading">{t("common.loading")}</div>
            ) : tagsError ? (
              <div className="tags-error">{tagsError}</div>
            ) : tags && tags.tags.length > 0 ? (
              <div className="tags-table-container">
                <table className="tags-table">
                  <thead>
                    <tr>
                      <th
                        className={`sortable-th ${tagsSortField === "name" ? "active" : ""}`}
                        onClick={() => handleTagsSort("name")}
                      >
                        {t("artifact.tagName")} {tagsSortField === "name" && <span className="sort-arrow">{tagsSortDir === "asc" ? "▲" : "▼"}</span>}
                      </th>
                      <th>{t("artifact.digest")}</th>
                      <th
                        className={`sortable-th ${tagsSortField === "size" ? "active" : ""}`}
                        onClick={() => handleTagsSort("size")}
                      >
                        {t("artifact.size")} {tagsSortField === "size" && <span className="sort-arrow">{tagsSortDir === "asc" ? "▲" : "▼"}</span>}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {[...tags.tags]
                      .sort((a, b) => {
                        const mul = tagsSortDir === "asc" ? 1 : -1;
                        if (tagsSortField === "name") return a.name.localeCompare(b.name) * mul;
                        return (a.size - b.size) * mul;
                      })
                      .map((tagInfo) => (
                        <tr key={tagInfo.name}>
                          <td>
                            <Link
                              to={`/artifact/${encodeURIComponent(decodedRepo)}/${encodeURIComponent(tagInfo.name)}`}
                              className="tag-link"
                            >
                              {tagInfo.name}
                            </Link>
                          </td>
                          <td className="tag-digest">{tagInfo.digest}</td>
                          <td>{tagInfo.size_human || tagInfo.size}</td>
                        </tr>
                      ))}
                  </tbody>
                </table>
              </div>
            ) : tags && tags.tags.length === 0 ? (
              <div className="tags-empty">{t("common.noData")}</div>
            ) : null}
          </div>
        )}
      </div>
    </div>
  );
}
