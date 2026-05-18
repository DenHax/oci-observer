import { useState } from "react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import type { ArtifactResponse } from "../../../shared/api/types";
import { AccordionSection } from "./AccordionSection";
import { ConfigContent } from "./ConfigContent";

interface ArtifactHeaderProps {
  artifact: ArtifactResponse | null;
  decodedRepo: string;
  decodedTag: string;
}

export function ArtifactHeader({ artifact, decodedRepo, decodedTag }: ArtifactHeaderProps) {
  const { t } = useTranslation();
  const [openSection, setOpenSection] = useState<string | null>("config");

  if (!artifact) return null;

  const toggleSection = (section: string) => {
    setOpenSection(openSection === section ? null : section);
  };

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
      </div>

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