export interface Tag {
  name: string;
  digest: string;
}

export interface TreeNode {
  name: string;
  type: 'directory' | 'repository';
  path: string;
  level: number;
  repo_count?: number;
  tags?: Tag[];
  size: number;
  size_human: string;
  reuse_coefficient?: number;
  storage_savings_bytes?: number;
}

export interface TreeResponse {
  nodes: TreeNode[];
  total_count: number;
  page: number;
  page_size: number;
  has_next: boolean;
}

export interface AuthStatus {
  authenticated: boolean;
  username: string;
  registry: string;
  expires_at: number;
}

export interface LoginRequest {
  registry: string;
  username: string;
  password: string;
}

export interface LoginResponse {
  session_id: string;
  username: string;
  registry: string;
  expires_at: number;
}

export interface LayersResponse {
  manifest_digest: string;
  architecture: string;
  os: string;
  os_version?: string;
  layers: Layer[];
  total_size: number;
  total_size_human: string;
}

export interface Layer {
  index: number;
  digest: string;
  size: number;
  size_human: string;
  command: string;
}

export interface ManifestResponse {
  repository: string;
  tag: string;
  digest: string;
  size: number;
  size_human: string;
  architecture: string;
  os: string;
  os_version?: string;
  layer_count: number;
}

export interface FilesystemNode {
  name: string;
  type: 'directory' | 'file';
  path: string;
  size: number;
  size_human: string;
  permissions?: string;
  uid?: number;
  gid?: number;
}

export interface FilesystemResponse {
  nodes: FilesystemNode[];
}

export interface ArtifactConfig {
  cmd: string[] | null;
  entrypoint: string[] | null;
  env: string[] | null;
  volumes: Record<string, unknown> | null;
  working_dir: string;
  user: string;
  exposed_ports: Record<string, unknown> | null;
}

export interface LayerInfo {
  index: number;
  digest: string;
  size: number;
  size_human: string;
  command: string;
}

export interface ArtifactResponse {
  repository: string;
  tag: string;
  digest: string;
  size: number;
  size_human: string;
  architecture: string;
  os: string;
  os_version?: string;
  layer_count: number;
  config: ArtifactConfig;
  annotations: Record<string, string>;
  subject?: string;
  tags: string[];
  layer_sizes: number[];
  layers: LayerInfo[];
  total_file_count?: number;
  overwritten_bytes?: number;
}

export type FileType = 'file' | 'directory' | 'symlink';

export interface FilesystemLayerNode {
  name: string;
  type: FileType;
  path: string;
  size: number;
  size_human: string;
  mode?: number;
  mode_string?: string;
  uid?: number;
  gid?: number;
  linkname?: string;
  change_type: 'added' | 'modified' | 'removed';
  children?: FilesystemLayerNode[];
}

export interface FilesystemLayerResponse {
  layer_index?: number;
  layer_digest?: string;
  total_files?: number;
  total_directories?: number;
  total_size?: number;
  nodes: FilesystemLayerNode[];
}

export interface LayerFileStats {
  total_files: number;
  added_files: number;
  modified_files: number;
  removed_files: number;
  written_bytes: number;
  overwritten_bytes: number;
  deleted_bytes: number;
}

export interface FileSizeEntry {
  rank?: number;
  path: string;
  size: number;
  size_human: string;
}

export interface LayerStatsResponse {
  layers: {
    index: number;
    size: number;
    percent: number;
    command: string;
    digest?: string;
    unarchived_fs_size?: number;
    file_stats?: LayerFileStats;
    fs_stats?: LayerFileStats;
    top_files?: FileSizeEntry[];
  }[];
  total_size: number;
  total_size_human: string;
}

export interface LayerUsageItem {
  index: number;
  digest: string;
  size: number;
  command: string;
  used_by: string[];
  coverage: number;
}

export interface LayersUsageResponse {
  repository: string;
  reuse_coefficient: number;
  storage_savings_bytes: number;
  tags: string[];
  layers: LayerUsageItem[];
}

export interface TagInfo {
  name: string;
  digest: string;
  size: number;
  size_human: string;
}

export interface TagsResponse {
  repository: string;
  tags: TagInfo[];
}

export interface ApiErrorResponse {
  code?: string;
  message?: string;
}