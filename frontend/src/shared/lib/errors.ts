import { ApiError } from "../api/client";

export function getErrorMessage(
  t: (key: string, options?: Record<string, unknown>) => string,
  error: unknown,
): string {
  if (error instanceof ApiError && error.code) {
    switch (error.code) {
      case "invalid_registry":
        return t("errors.invalidRegistry");
      case "invalid_credentials":
        return t("errors.invalidCredentials");
      case "artifact_not_found":
        return t("errors.artifactNotFound");
      case "indexing_not_ready":
        return t("errors.indexingNotReady");
      case "registry_unreachable":
        return t("errors.registryUnreachable");
      default:
        return t("errors.default");
    }
  }

  if (error instanceof Error) {
    return error.message;
  }

  return t("errors.default");
}
