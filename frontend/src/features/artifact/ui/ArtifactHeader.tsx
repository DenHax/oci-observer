import { useState, useMemo } from "react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import type { ArtifactResponse, TagInfo, LayersUsageResponse } from "../../../shared/api/types";
import { computeLrc, getLrcColorClass } from "../../../shared/lib/lrc";
import { formatBytes } from "../../../shared/lib/format";
import { AccordionSection } from "./AccordionSection";
import { ConfigContent } from "./ConfigContent";

interface ArtifactHeaderProps {
  artifact: ArtifactResponse | null;
  decodedRepo: string;
  decodedTag: string;
  tags?: TagInfo[] | null;
  layersUsage?: LayersUsageResponse | null;
}

export function ArtifactHeader({ artifact, decodedRepo, decodedTag, tags, layersUsage }: ArtifactHeaderProps) {
  const { t } = useTranslation();
  const [openSection, setOpenSection] = useState<string | null>("config");

  const toggleSection = (section: string) => {
    setOpenSection(openSection === section ? null : section);
  };

  const lrcResult = useMemo(() => {
    if (!layersUsage) return null;
    return computeLrc(layersUsage);
  }, [layersUsage]);

  if (!artifact) return null;

  return (
    <div className="artifact-header">
      <Link to="/" className="back-link">← {t("tree.title")}</Link>
      <h1 className="artifact-title">{decodedRepo}:{decodedTag}</h1>

      <div className="artifact-meta-grid">
        <div className="meta-item">
          <span className="meta-label">{t("artifact.architecture")}</span>
          <span className="meta-value">{artifact.architecture}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">{t("artifact.os")}</span>
          <span className="meta-value">{artifact.os}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">{t("artifact.size")}</span>
          <span className="meta-value">{artifact.size_human}</span>
        </div>
        <div className="meta-item">
          <span className="meta-label">{t("artifact.layerCount")}</span>
          <span className="meta-value">{artifact.layer_count}</span>
        </div>
        {lrcResult ? (
          <div className="meta-item">
            <span className="meta-label">LRC</span>
            <span className="meta-value lrc-meta">
              <span className={`lrc-dot ${getLrcColorClass(lrcResult.reuseCoefficient)}`} />
              {lrcResult.reuseCoefficient.toFixed(2)}
              <span className="lrc-savings"> · {t("lrc.saved")}: {formatBytes(lrcResult.storageSavingsBytes)}</span>
            </span>
          </div>
        ) : (
          <div className="meta-item">
            <span className="meta-label">LRC</span>
            <span className="meta-value lrc-meta lrc-meta-loading">—</span>
          </div>
        )}
      </div>

      {tags && tags.length > 0 && (
        <div className="artifact-tags-section">
          <h3 className="artifact-tags-title">{t("artifact.tags")}</h3>
          <table className="artifact-tags-table">
            <thead>
              <tr>
                <th>{t("artifact.tagName")}</th>
                <th>{t("artifact.size")}</th>
              </tr>
            </thead>
            <tbody>
              {tags.map((tagInfo) => (
                <tr key={tagInfo.name} className={tagInfo.name === decodedTag ? "row-current" : ""}>
                  <td>
                    {tagInfo.name === decodedTag ? (
                      <span className="tag-current-label">{tagInfo.name}</span>
                    ) : (
                      <Link
                        to={`/artifact/${encodeURIComponent(decodedRepo)}/${encodeURIComponent(tagInfo.name)}`}
                        className="tag-link"
                      >
                        {tagInfo.name}
                      </Link>
                    )}
                  </td>
                  <td className="tag-size">{tagInfo.size_human || tagInfo.size}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <div className="artifact-accordions">
        <AccordionSection
          title={t("artifact.configuration")}
          isOpen={openSection === "config"}
          onToggle={() => toggleSection("config")}
        >
          <ConfigContent config={artifact.config} />
        </AccordionSection>

        <AccordionSection
          title={t("artifact.annotations")}
          isOpen={openSection === "annotations"}
          onToggle={() => toggleSection("annotations")}
        >
          <pre className="json-content">
            {JSON.stringify(artifact.annotations, null, 2)}
          </pre>
        </AccordionSection>

        {artifact.subject && (
          <AccordionSection
            title={t("artifact.subject")}
            isOpen={openSection === "subject"}
            onToggle={() => toggleSection("subject")}
          >
            <pre className="json-content">{artifact.subject}</pre>
          </AccordionSection>
        )}
      </div>
    </div>
  );
}
