# OCI Registry Data Model (текстовое представление)

## 1. Registry

```yaml
Registry:
  fields:
    host: Domain
    port: int

  relationships:
    repositories:
      type: one-to-many
      target: RepositoryNS
      cardinality: "1 -> *"
```

Описание:

- Registry — корневой реестр OCI.
- Содержит namespace-репозитории (`RepositoryNS`).

---

## 2. Repository Namespace

```yaml
RepositoryNS:
  fields:
    name: Path

  relationships:
    registry:
      type: many-to-one
      target: Registry
      cardinality: "* -> 1"

    manifests:
      type: one-to-many
      target: Manifest
      cardinality: "1 -> *"

    tags:
      type: one-to-many
      target: Tag
      cardinality: "1 -> *"

    blobs:
      type: one-to-many
      target: Blob
      cardinality: "1 -> *"
```

Описание:

- RepositoryNS — OCI repository namespace.
- Пример:
  - `library/nginx`
  - `myorg/backend`

---

## 3. Tag

```yaml
Tag:
  fields:
    tagname: String

  relationships:
    repository:
      type: many-to-one
      target: RepositoryNS
      cardinality: "* -> 1"

    manifest:
      type: one-to-one
      target: Manifest
      cardinality: "1 -> 1"
```

Описание:

- Tag связывает человекочитаемое имя (`latest`, `1.0`, `stable`) с конкретным Manifest.

---

## 4. Manifest (базовый тип)

```yaml
Manifest:
  fields:
    digest: SHA
    mediaType: MediaType
    artifactType: MediaType

  relationships:
    repository:
      type: many-to-one
      target: RepositoryNS
      cardinality: "* -> 1"

    blobs:
      type: many-to-many
      target: Blob
      cardinality: "* <-> *"

    subject:
      type: optional-many-to-one
      target: Blob
      cardinality: "* -> 0..1"
      description: "is subject for"

  inheritance:
    subclasses:
      - ImageIndex
      - ImageSpec
      - Artifact
```

Описание:

- Manifest — центральная сущность OCI.
- Представляет:
  - OCI image manifest
  - OCI index
  - OCI artifact manifest

---

# Специализации Manifest

---

## 5. Image Index

```yaml
ImageIndex:
  extends: Manifest

  mediaType: application/vnd.oci.image.index.v1+json

  fields:
    manifests: Descriptor[]
    subject: Descriptor
    annotations: String[]
```

Описание:

- OCI multi-platform index / manifest list.
- Содержит ссылки на другие manifests.

---

## 6. Image Spec (OCI Image Manifest)

```yaml
ImageSpec:
  extends: Manifest

  mediaType: application/vnd.oci.image.manifest.v1+json

  fields:
    config: Descriptor
    layers: Descriptor[]
    subject: Descriptor
    annotations: String[]
```

Описание:

- OCI image manifest.
- Содержит:
  - config blob
  - image layers

---

## 7. Artifact

```yaml
Artifact:
  extends: Manifest
```

Описание:

- OCI artifact manifest.
- Используется для:
  - SBOM
  - signatures
  - attestations
  - Helm charts
  - WASM
  - arbitrary OCI artifacts

---

# Blob

```yaml
Blob:
  fields:
    digest: SHA

  relationships:
    repositories:
      type: many-to-many
      target: RepositoryNS
      cardinality: "* <-> *"

    manifests:
      type: many-to-many
      target: Manifest
      cardinality: "* <-> *"
```

Описание:

- Blob — бинарный OCI object:
  - layer
  - config
  - artifact payload
  - arbitrary binary content

---

# Descriptor (логическая структура)

На диаграмме `Descriptor` явно не раскрыт, но используется в `ImageIndex` и `ImageSpec`.

Типичная OCI Descriptor структура:

```yaml
Descriptor:
  fields:
    mediaType: string
    digest: string
    size: int64
    annotations: map<string,string>
```

---

# Связи (сводно)

```text
Registry
 └── RepositoryNS
      ├── Tag
      │    └── Manifest
      │
      ├── Manifest
      │    ├── ImageIndex
      │    ├── ImageSpec
      │    └── Artifact
      │
      └── Blob
```

---

# Ключевая логика OCI

## Tag → Manifest

```text
tag "latest"
    ↓
manifest sha256:abcd...
```

---

## Manifest → Blob

Manifest ссылается на blobs:

```text
Manifest
 ├── config blob
 ├── layer blob #1
 ├── layer blob #2
 └── artifact payload blob
```

---

## Image Index → Image Manifests

```text
ImageIndex
 ├── linux/amd64 manifest
 ├── linux/arm64 manifest
 └── windows manifest
```
