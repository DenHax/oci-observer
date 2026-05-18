import { useTranslation } from "react-i18next";
import type { ArtifactResponse } from "../../../shared/api/types";

interface ConfigContentProps {
  config: ArtifactResponse["config"];
}

export function ConfigContent({ config }: ConfigContentProps) {
  const { t } = useTranslation();

  return (
    <div className="config-content">
      <div className="config-table">
        <div className="config-row">
          <span className="config-label">Working Dir</span>
          <span className="config-value">{config.working_dir || "-"}</span>
        </div>
        <div className="config-row">
          <span className="config-label">User</span>
          <span className="config-value">{config.user || "-"}</span>
        </div>
        {config.cmd && (
          <div className="config-row">
            <span className="config-label">CMD</span>
            <span className="config-value">{config.cmd.join(" ")}</span>
          </div>
        )}
        {config.entrypoint && (
          <div className="config-row">
            <span className="config-label">Entrypoint</span>
            <span className="config-value">{config.entrypoint.join(" ")}</span>
          </div>
        )}
      </div>

      {config.env && config.env.length > 0 && (
        <div className="config-section">
          <h4 className="config-section-title">{t("artifact.env")}</h4>
          <div className="env-table">
            <div className="env-header">
              <span>Key</span>
              <span>Value</span>
            </div>
            {config.env.map((envVar, idx) => {
              const [key, ...valueParts] = envVar.split("=");
              return (
                <div key={idx} className="env-row">
                  <span className="env-key">{key}</span>
                  <span className="env-value">{valueParts.join("=")}</span>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {config.volumes && Object.keys(config.volumes).length > 0 && (
        <div className="config-section">
          <h4 className="config-section-title">{t("artifact.volumes")}</h4>
          <div className="volumes-list">
            {Object.keys(config.volumes).map((vol) => (
              <div key={vol} className="volume-item">{vol}</div>
            ))}
          </div>
        </div>
      )}

      {config.exposed_ports && Object.keys(config.exposed_ports).length > 0 && (
        <div className="config-section">
          <h4 className="config-section-title">{t("artifact.exposedPorts")}</h4>
          <div className="ports-list">
            {Object.keys(config.exposed_ports).map((port) => (
              <span key={port} className="port-item">{port}</span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}