# Graph Report - .  (2026-06-08)

## Corpus Check
- 91 files · ~57,013 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 889 nodes · 1483 edges · 48 communities (44 shown, 4 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 157 edges (avg confidence: 0.82)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- [[_COMMUNITY_Frontend Artifact UI|Frontend Artifact UI]]
- [[_COMMUNITY_Frontend Artifact Types|Frontend Artifact Types]]
- [[_COMMUNITY_Core Backend Infrastructure|Core Backend Infrastructure]]
- [[_COMMUNITY_Integration Test Helpers|Integration Test Helpers]]
- [[_COMMUNITY_Filesystem Node Types|Filesystem Node Types]]
- [[_COMMUNITY_Project Concepts & Use Cases|Project Concepts & Use Cases]]
- [[_COMMUNITY_Architecture Class Design|Architecture Class Design]]
- [[_COMMUNITY_SQLite Cache Storage|SQLite Cache Storage]]
- [[_COMMUNITY_Layer Statistics Types|Layer Statistics Types]]
- [[_COMMUNITY_Frontend Dependencies|Frontend Dependencies]]
- [[_COMMUNITY_OCI Domain ER Model|OCI Domain ER Model]]
- [[_COMMUNITY_Artifact & Registry Service|Artifact & Registry Service]]
- [[_COMMUNITY_Architectural Layer Model|Architectural Layer Model]]
- [[_COMMUNITY_Registry Tree Traversal|Registry Tree Traversal]]
- [[_COMMUNITY_Frontend API Client|Frontend API Client]]
- [[_COMMUNITY_Backend Configuration|Backend Configuration]]
- [[_COMMUNITY_Auth & Session Handling|Auth & Session Handling]]
- [[_COMMUNITY_Registry Client Mocks|Registry Client Mocks]]
- [[_COMMUNITY_Registry Client Core|Registry Client Core]]
- [[_COMMUNITY_App TypeScript Config|App TypeScript Config]]
- [[_COMMUNITY_Node TypeScript Config|Node TypeScript Config]]
- [[_COMMUNITY_Frontend Auth & Layout|Frontend Auth & Layout]]
- [[_COMMUNITY_Chen ER Diagram Entities|Chen ER Diagram Entities]]
- [[_COMMUNITY_Filesystem Diff Logic|Filesystem Diff Logic]]
- [[_COMMUNITY_Registry Service Params|Registry Service Params]]
- [[_COMMUNITY_ZOT Registry Config|ZOT Registry Config]]
- [[_COMMUNITY_TAR Filesystem Extraction|TAR Filesystem Extraction]]
- [[_COMMUNITY_Registry Client Test Mocks|Registry Client Test Mocks]]
- [[_COMMUNITY_Layer Analytics Frontend|Layer Analytics Frontend]]
- [[_COMMUNITY_Filesystem View Frontend|Filesystem View Frontend]]
- [[_COMMUNITY_Artifact Detail Panels|Artifact Detail Panels]]
- [[_COMMUNITY_FSView Service|FSView Service]]
- [[_COMMUNITY_Layer Descriptor Wrappers|Layer Descriptor Wrappers]]
- [[_COMMUNITY_i18n English Locale|i18n English Locale]]
- [[_COMMUNITY_i18n Russian Locale|i18n Russian Locale]]
- [[_COMMUNITY_TAR Extraction Tests|TAR Extraction Tests]]
- [[_COMMUNITY_Branding & Logos|Branding & Logos]]
- [[_COMMUNITY_Text File Detection|Text File Detection]]
- [[_COMMUNITY_Tree API Fields|Tree API Fields]]
- [[_COMMUNITY_Repository API Fields|Repository API Fields]]
- [[_COMMUNITY_Test Registry Images|Test Registry Images]]
- [[_COMMUNITY_Data Model Progression|Data Model Progression]]
- [[_COMMUNITY_FSResult Types|FSResult Types]]
- [[_COMMUNITY_CORS Middleware|CORS Middleware]]
- [[_COMMUNITY_Root TypeScript Config|Root TypeScript Config]]
- [[_COMMUNITY_Image Copy Script|Image Copy Script]]
- [[_COMMUNITY_PlantUML Guidelines|PlantUML Guidelines]]

## God Nodes (most connected - your core abstractions)
1. `artifact` - 42 edges
2. `artifact` - 42 edges
3. `setupTestServer()` - 23 edges
4. `Handler` - 23 edges
5. `SQLite` - 21 edges
6. `compilerOptions` - 20 edges
7. `compilerOptions` - 18 edges
8. `Cache` - 17 edges
9. `T` - 16 edges
10. `login()` - 14 edges

## Surprising Connections (you probably didn't know these)
- `OCI Registry Viewer` --conceptually_related_to--> `OCI Infrastructure Stack`  [INFERRED]
  AGENTS.md → docker-compose.yml
- `OpenAPI Specification` --references--> `Go Backend Application`  [INFERRED]
  openapi.yaml → backend/AGENTS.md
- `OpenAPI Specification` --references--> `React + TypeScript Frontend`  [INFERRED]
  openapi.yaml → frontend/AGENTS.md
- `OCI Registry Viewer` --conceptually_related_to--> `Go Backend Application`  [INFERRED]
  AGENTS.md → backend/AGENTS.md
- `OCI Registry Viewer` --conceptually_related_to--> `React + TypeScript Frontend`  [INFERRED]
  AGENTS.md → frontend/AGENTS.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Backend Domain Layer Modules** — backend_agents_registry_domain, backend_agents_artifact_domain, backend_agents_fsview_domain, backend_agents_session_domain [EXTRACTED 1.00]
- **Core OCI Data Model Entities** — docs_oci_jpg_to_yaml_registry_entity, docs_oci_jpg_to_yaml_repository_ns, docs_oci_jpg_to_yaml_manifest_entity, docs_oci_jpg_to_yaml_tag_entity, docs_oci_jpg_to_yaml_blob_entity [EXTRACTED 1.00]
- **OCI Registry Domain Entities** — docs_er_registry, docs_er_repositoryns, docs_er_tag, docs_er_manifest, docs_er_imagespec, docs_er_imageindex, docs_er_blob, docs_er_descriptor [EXTRACTED 1.00]
- **System & Auth Entities** — docs_er_user, docs_er_session [EXTRACTED 1.00]
- **Analytics Entities** — docs_er_layerstat, docs_er_layerusage, docs_er_topfileentry [EXTRACTED 1.00]
- **Cache & Index Entities** — docs_er_cachedlayer, docs_er_cachedfile, docs_er_fsnode [EXTRACTED 1.00]
- **Three-Level Data Model Abstraction** — docs_er_conceptual_model, docs_er_logical_model, docs_er_physical_model [EXTRACTED 1.00]
- **OCI Registry ER Diagram Entities** — docs_er_oci_registry, docs_er_oci_repository, docs_er_oci_tag, docs_er_oci_image, docs_er_oci_layer, docs_er_oci_file [EXTRACTED 1.00]
- **Application layer (Handler → Service)** — backend_docs_er_class_handler, backend_docs_er_class_registryservice, backend_docs_er_class_registryserviceimpl, backend_docs_er_class_artifactservice [EXTRACTED 1.00]
- **Registry layer (Client + Tree)** — backend_docs_er_class_registryclient, backend_docs_er_class_registryclientimpl, backend_docs_er_class_treetraverser, backend_docs_er_class_registrytree, backend_docs_er_class_imageinfo, backend_docs_er_class_layerinfo [EXTRACTED 1.00]
- **Data layer (FS + Stats + Cache)** — backend_docs_er_class_fsview, backend_docs_er_class_fsnode, backend_docs_er_class_layerdiffstats, backend_docs_er_class_layerstats, backend_docs_er_class_topfileentry, backend_docs_er_class_cache [EXTRACTED 1.00]
- **Auth layer (Session + Auth)** — backend_docs_er_class_sessionstore, backend_docs_er_class_authhandler [EXTRACTED 1.00]
- **OCI Core relationship chain: Registry → Repository → Tag → Manifest → Blob** — backend_docs_oci_scheme_registry, backend_docs_oci_scheme_repositoryns, backend_docs_oci_scheme_tag, backend_docs_oci_scheme_manifest, backend_docs_oci_scheme_blob [EXTRACTED 1.00]
- **Manifest inheritance: ImageIndex, ImageSpec, Artifact** — backend_docs_oci_scheme_manifest, backend_docs_oci_scheme_imageindex, backend_docs_oci_scheme_imagespec, backend_docs_oci_scheme_artifact [EXTRACTED 1.00]
- **Conceptual core: Registry → Repository → Tag → Manifest → Descriptor → Blob** — backend_docs_tmp_conc_registry, backend_docs_tmp_conc_repository, backend_docs_tmp_conc_tag, backend_docs_tmp_conc_manifest, backend_docs_tmp_conc_descriptor, backend_docs_tmp_conc_blob [EXTRACTED 1.00]
- **Manifest specialization hierarchy** — backend_docs_tmp_conc_manifest, backend_docs_tmp_conc_imagespec, backend_docs_tmp_conc_imageindex [EXTRACTED 1.00]
- **Cache chain: Blob → CachedLayer → CachedFile → FSNode** — backend_docs_tmp_log_blob, backend_docs_tmp_log_cachedlayer, backend_docs_tmp_log_cachedfile, backend_docs_tmp_log_fsnode [EXTRACTED 1.00]
- **Analytics chain: Blob → LayerStat → TopFileEntry** — backend_docs_tmp_log_blob, backend_docs_tmp_log_layerstat, backend_docs_tmp_log_topfileentry [EXTRACTED 1.00]
- **Physical SQLite schema: image_layers + file_index** — backend_docs_tmp_phys_imagelayers, backend_docs_tmp_phys_fileindex [EXTRACTED 1.00]
- **Data model progression: conceptual → logical → physical** — backend_docs_tmp_conc_conc, backend_docs_tmp_log_log, backend_docs_tmp_phys_phys [INFERRED 0.95]

## Communities (48 total, 4 thin omitted)

### Community 0 - "Frontend Artifact UI"
Cohesion: 0.05
Nodes (42): artifact, addedFiles, analytics, annotations, architecture, change, command, configuration (+34 more)

### Community 1 - "Frontend Artifact Types"
Cohesion: 0.05
Nodes (42): artifact, addedFiles, analytics, annotations, architecture, change, command, configuration (+34 more)

### Community 2 - "Core Backend Infrastructure"
Cohesion: 0.09
Nodes (27): Context, Credentials, Duration, Logger, Duration, T, Cache, NewCache() (+19 more)

### Community 3 - "Integration Test Helpers"
Cohesion: 0.15
Nodes (33): T, Context, Duration, Time, collectFSNodes(), getEnvOrDefault(), getPassword(), getRegistryURL() (+25 more)

### Community 4 - "Filesystem Node Types"
Cohesion: 0.10
Nodes (28): ArtifactResult, Cache, Context, Credentials, FileContentResult, FileInfo, FileSizeEntry, FSNode (+20 more)

### Community 5 - "Project Concepts & Use Cases"
Cohesion: 0.06
Nodes (37): Artifact Filesystem Navigation, Explicit Contracts Rule, Layers × Tags Analytics Dashboard, Lazy Loading and Server-Side Pagination, OCI Registry Viewer, Registry Tree Navigation, Self-Documenting Code Principle, Space Usage Analysis (+29 more)

### Community 6 - "Architecture Class Design"
Cohesion: 0.09
Nodes (35): ArtifactService class, AuthHandler class, Cache class, Class Diagram: Model Classes of Viewer OCI Registry, FSNode class, FSView class, Future features: CompareArtifacts, GenerateReport, ExportStats, Handler class (+27 more)

### Community 7 - "SQLite Cache Storage"
Cohesion: 0.15
Nodes (15): Context, Time, T, FileEntry, ImageLayer, SQLite, NewSQLite(), TestGetFileByPath() (+7 more)

### Community 8 - "Layer Statistics Types"
Cohesion: 0.07
Nodes (29): FileSizeEntry, FSNode, LayerFileStats, LayerStatItem, ConfigLayer, LayerUsageItem, TagInfo, ArtifactResult (+21 more)

### Community 9 - "Frontend Dependencies"
Cohesion: 0.07
Nodes (29): dependencies, i18next, react, react-dom, react-i18next, react-router-dom, recharts, devDependencies (+21 more)

### Community 10 - "OCI Domain ER Model"
Cohesion: 0.13
Nodes (29): Blob (Блоб), Conceptual Data Model (ERD), Descriptor (Дескриптор), ImageIndex (Индекс), ImageSpec (Образ), Manifest (Манифест), OCI Registry conceptual package, Registry (Реестр) (+21 more)

### Community 11 - "Artifact & Registry Service"
Cohesion: 0.20
Nodes (17): ArtifactService, GetSessionFromContext(), Session, Context, LayersByDigestParams, LayersResult, Logger, ManifestResult (+9 more)

### Community 12 - "Architectural Layer Model"
Cohesion: 0.13
Nodes (28): Analytics & Statistics Layer, Blob, Cache & Index Layer, CachedFile, CachedLayer, Descriptor, OCI Domain Layer, FSNode (Filesystem Node) (+20 more)

### Community 13 - "Registry Tree Traversal"
Cohesion: 0.16
Nodes (24): Context, Logger, RegistryClient, TreeParams, TreeResult, TreeTraverser, T, Node (+16 more)

### Community 14 - "Frontend API Client"
Cohesion: 0.10
Nodes (19): ArtifactConfig, AuthStatus, FilesystemLayerNode, FilesystemNode, FilesystemResponse, FileType, Layer, LayerFileStats (+11 more)

### Community 15 - "Backend Configuration"
Cohesion: 0.15
Nodes (24): FSNode, LayerStatItem, T, Config, getEnv(), Load(), FileStats, FileStats (+16 more)

### Community 16 - "Auth & Session Handling"
Cohesion: 0.14
Nodes (17): AuthMiddleware(), GetSessionIDFromContext(), NewAuthHandler(), AuthHandler, LoginRequest, LoginResponse, StatusResponse, Context (+9 more)

### Community 17 - "Registry Client Mocks"
Cohesion: 0.15
Nodes (12): Context, Credentials, ImageInfo, ManifestInfo, T, mockClient, assertAnError(), TestFormatSize() (+4 more)

### Community 18 - "Registry Client Core"
Cohesion: 0.17
Nodes (12): Authenticator, Context, Logger, ImageConfig, Platform, parsePlatform(), Credentials, ImageConfig (+4 more)

### Community 19 - "App TypeScript Config"
Cohesion: 0.09
Nodes (21): compilerOptions, allowImportingTsExtensions, erasableSyntaxOnly, jsx, lib, module, moduleDetection, moduleResolution (+13 more)

### Community 20 - "Node TypeScript Config"
Cohesion: 0.10
Nodes (19): compilerOptions, allowImportingTsExtensions, erasableSyntaxOnly, lib, module, moduleDetection, moduleResolution, noEmit (+11 more)

### Community 21 - "Frontend Auth & Layout"
Cohesion: 0.18
Nodes (12): api, AuthContext, AuthContextType, AuthProvider(), useAuth(), Layout(), authStorage, StoredAuth (+4 more)

### Community 22 - "Chen ER Diagram Entities"
Cohesion: 0.18
Nodes (19): Chen Notation ER Diagram, MAKES relationship, ORDER, ORDER.created_at, ORDER.id (key), USER, USER.email, USER.id (key) (+11 more)

### Community 23 - "Filesystem Diff Logic"
Cohesion: 0.26
Nodes (15): FileInfo, TreeNode, FSResult, ApplyChangeType(), applyChangeTypeToNode(), ComputeDiff(), containsIgnoreCase(), containsSubstring() (+7 more)

### Community 24 - "Registry Service Params"
Cohesion: 0.22
Nodes (13): Context, LayersByDigestParams, LayersResult, Logger, ManifestResult, RegistryClient, TreeParams, TreeResult (+5 more)

### Community 25 - "ZOT Registry Config"
Cohesion: 0.12
Nodes (16): htpasswd, distSpecVersion, extensions, search, ui, path, http, address (+8 more)

### Community 26 - "TAR Filesystem Extraction"
Cohesion: 0.28
Nodes (15): TreeNode, BuildDiffTree(), FileInfo, BuildFileTree(), calculateLevel(), ExtractFilesFromFile(), ExtractFilesFromTar(), FormatMode() (+7 more)

### Community 27 - "Registry Client Test Mocks"
Cohesion: 0.25
Nodes (5): Context, Credentials, ImageInfo, ManifestInfo, mockRegistryClient

### Community 28 - "Layer Analytics Frontend"
Cohesion: 0.31
Nodes (9): LayerStatsResponse, LayersUsageResponse, formatBytes(), AnalyticsView(), AnalyticsViewProps, ExpandedPaths, TabType, LayersView() (+1 more)

### Community 29 - "Filesystem View Frontend"
Cohesion: 0.24
Nodes (9): FilesystemLayerResponse, ExpandedPaths, FilesystemView(), FilesystemViewProps, filterTreeNodes(), ExpandedPaths, FsTableRowProps, FsTableRows() (+1 more)

### Community 30 - "Artifact Detail Panels"
Cohesion: 0.31
Nodes (7): ArtifactResponse, AccordionSection(), AccordionSectionProps, ArtifactHeader(), ArtifactHeaderProps, ConfigContent(), ConfigContentProps

### Community 31 - "FSView Service"
Cohesion: 0.29
Nodes (7): Cache, Context, FileContentResult, FSView, NewFSView(), LayerStat, LayerStat

### Community 32 - "Layer Descriptor Wrappers"
Cohesion: 0.24
Nodes (4): Hash, MediaType, ReadCloser, layerAdapter

### Community 33 - "i18n English Locale"
Cohesion: 0.20
Nodes (8): common, error, loading, language, en, ru, nav, logout

### Community 34 - "i18n Russian Locale"
Cohesion: 0.22
Nodes (8): common, error, loading, language, en, ru, nav, logout

### Community 35 - "TAR Extraction Tests"
Cohesion: 0.43
Nodes (7): T, TestBuildFileTree(), TestComputeDiff(), TestExtractFilesFromTar(), TestFilterNodes(), TestFormatMode(), TestIsTextFile()

### Community 36 - "Branding & Logos"
Cohesion: 0.40
Nodes (6): OCI Registry Scheme Diagram, System Architecture Concept, React Logo SVG, React Framework, Vite Logo SVG, Vite Build Tool

### Community 37 - "Text File Detection"
Cohesion: 0.60
Nodes (5): hasTextExtension(), hasTextMagicBytes(), isLikelyText(), IsTextFile(), ReadFileContent()

### Community 38 - "Tree API Fields"
Cohesion: 0.33
Nodes (6): tree, name, repositories, size, tags, title

### Community 39 - "Repository API Fields"
Cohesion: 0.33
Nodes (6): tree, name, repositories, size, tags, title

### Community 40 - "Test Registry Images"
Cohesion: 0.40
Nodes (4): zot.denhax.ru, repositories, zot.dhlaptop.duckdns.org, repositories

### Community 41 - "Data Model Progression"
Cohesion: 0.50
Nodes (4): Conceptual Data Model, Logical Data Model, OCI Registry ER Diagram, Physical Data Model (SQLite)

### Community 42 - "FSResult Types"
Cohesion: 0.67
Nodes (3): FileContentResult, FSResult, TreeNode

## Knowledge Gaps
- **298 isolated node(s):** `SessionResponse`, `FSNode`, `LayerStatItem`, `FileStats`, `TopFileEntry` (+293 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `main()` connect `Auth & Session Handling` to `Core Backend Infrastructure`, `Integration Test Helpers`, `Filesystem Node Types`, `Artifact & Registry Service`, `Backend Configuration`, `Registry Service Params`?**
  _High betweenness centrality (0.180) - this node is a cross-community bridge._
- **Are the 6 inferred relationships involving `setupTestServer()` (e.g. with `AuthMiddleware()` and `NewAuthHandler()`) actually correct?**
  _`setupTestServer()` has 6 INFERRED edges - model-reasoned connections that need verification._
- **What connects `SessionResponse`, `FSNode`, `LayerStatItem` to the rest of the system?**
  _309 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Frontend Artifact UI` be split into smaller, more focused modules?**
  _Cohesion score 0.047619047619047616 - nodes in this community are weakly interconnected._
- **Should `Frontend Artifact Types` be split into smaller, more focused modules?**
  _Cohesion score 0.047619047619047616 - nodes in this community are weakly interconnected._
- **Should `Core Backend Infrastructure` be split into smaller, more focused modules?**
  _Cohesion score 0.08974358974358974 - nodes in this community are weakly interconnected._
- **Should `Integration Test Helpers` be split into smaller, more focused modules?**
  _Cohesion score 0.145748987854251 - nodes in this community are weakly interconnected._