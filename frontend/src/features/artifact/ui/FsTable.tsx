import type { FilesystemLayerResponse } from "../../../shared/api/types";

interface ExpandedPaths {
  [path: string]: boolean;
}

interface FsTableRowsProps {
  nodes: FilesystemLayerResponse["nodes"];
  depth: number;
  expandedPaths: ExpandedPaths;
  onToggleExpand: (path: string) => void;
  fsMode?: "full" | "diff";
}

export function FsTableRows({
  nodes,
  depth,
  expandedPaths,
  onToggleExpand,
  fsMode,
}: FsTableRowsProps) {
  if (!nodes || nodes.length === 0) return null;

  return (
    <>
      {nodes.map((node, index) => (
        <FsTableRow
          key={`${node.path}-${index}`}
          node={node}
          depth={depth}
          expandedPaths={expandedPaths}
          onToggleExpand={onToggleExpand}
          fsMode={fsMode}
        />
      ))}
    </>
  );
}

interface FsTableRowProps {
  node: FilesystemLayerResponse["nodes"][0];
  depth: number;
  expandedPaths: ExpandedPaths;
  onToggleExpand: (path: string) => void;
  fsMode?: "full" | "diff";
}

export function FsTableRow({
  node,
  depth,
  expandedPaths,
  onToggleExpand,
  fsMode,
}: FsTableRowProps) {
  const isExpanded = expandedPaths[node.path];
  const isDirectory = node.type === "directory";
  const isSymlink = node.type === "symlink";
  const effectiveChangeType = node.change_type || (fsMode === "diff" ? "added" : "");

  const getChangeTypeClass = (changeType: string) => {
    switch (changeType) {
      case "added":
        return "change-added";
      case "modified":
        return "change-modified";
      case "removed":
        return "change-removed";
      default:
        return "";
    }
  };

  const formatMode = (node: FilesystemLayerResponse["nodes"][0]): string => {
    return node.mode_string || node.mode?.toString() || "-";
  };

  const formatUidGid = (uid?: number, gid?: number): string => {
    if (uid === undefined || gid === undefined) return "-";
    return `${uid}:${gid}`;
  };

  const formatSize = (node: FilesystemLayerResponse["nodes"][0]): string => {
    if (node.size_human) return node.size_human;
    if (node.size === 0) return "-";
    const k = 1024;
    const sizes = ["B", "KB", "MB", "GB"];
    const i = Math.floor(Math.log(node.size) / Math.log(k));
    return parseFloat((node.size / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
  };

  const depthPadding = depth * 20;

  return (
    <>
      <tr className={`fs-row ${getChangeTypeClass(effectiveChangeType)}`}>
        <td className="col-icon">
          {isDirectory ? (
            <span
              className="fs-expand-icon"
              onClick={() => onToggleExpand(node.path)}
            >
              {isExpanded ? "▼" : "▶"}
            </span>
          ) : null}
        </td>
        <td className="col-name" style={{ paddingLeft: `${depthPadding + 8}px` }}>
          <span className="fs-icon">
            {isSymlink ? "🔗" : isDirectory ? (isExpanded ? "📂" : "📁") : "📄"}
          </span>
          <span className="fs-name">{node.name}</span>
          {isSymlink && node.linkname && (
            <span className="fs-linkname"> → {node.linkname}</span>
          )}
        </td>
        <td className="col-mode">{formatMode(node)}</td>
        <td className="col-uidgid">{formatUidGid(node.uid, node.gid)}</td>
        <td className="col-size">{formatSize(node)}</td>
        <td className="col-change">
          {effectiveChangeType && (
            <span
              className={`change-badge ${getChangeTypeClass(effectiveChangeType)}`}
            >
              {effectiveChangeType}
            </span>
          )}
        </td>
      </tr>
      {isDirectory && isExpanded && node.children && (
        <FsTableRows
          nodes={node.children}
          depth={depth + 1}
          fsMode={fsMode}
          expandedPaths={expandedPaths}
          onToggleExpand={onToggleExpand}
        />
      )}
    </>
  );
}