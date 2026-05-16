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
  config: Record<string, unknown>;
  annotations: Record<string, string>;
  subject?: string;
  tags: string[];
  layer_sizes: number[];
  total_file_count?: number;
  overwritten_bytes?: number;
}

export interface FilesystemLayerNode {
  name: string;
  type: 'directory' | 'file';
  path: string;
  size: number;
  size_human: string;
  mode?: number;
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

export interface LayerStatsResponse {
  layers: { index: number; size: number; percent: number }[];
  total_size: number;
  total_size_human: string;
}

export interface LayersUsageResponse {
  repository: string;
  tags: string[];
  layers: {
    index: number;
    digest: string;
    size: number;
    used_by: string[];
  }[];
}
