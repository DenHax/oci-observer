# Спецификация диаграмм OCI Registry Viewer

## 1. Статические модели

### 1.1. Диаграмма пакетов

```mermaid
graph TD
    subgraph Frontend
        subgraph Pages
            TreePage
            ArtifactPage
        end
        subgraph Components
            TreeView
            ArtifactView
            LayerStats
        end
    end

    subgraph Backend
        subgraph Transport
            Handler
            AuthMiddleware
        end
        subgraph Service
            RegistryService
            ArtifactService
        end
        subgraph RegistryClient
            Client
        end
        subgraph Cache
            Cache
            SQLite
        end
        subgraph Auth
            AuthHandler
        end
        subgraph Session
            Session
            MemoryStore
        end
    end

    Frontend --- Backend
    Service --- Transport
    Service --- RegistryClient
    Service --- Cache
    Transport --- Auth
    Auth --- Session
```

Таблица 1 – спецификация пакетов

| Имя | Пакет | Список классов | Список пакетов | Описание |
|-----|-------|----------------|----------------|----------|
| Frontend | - | - | Pages, Components | Фронтенд-компоненты приложения |
| Pages | Frontend | TreePage, ArtifactPage | - | Страницы с динамически подгружаемым контентом |
| Components | Frontend | TreeView, ArtifactView, LayerStats | - | Переиспользуемые UI-компоненты |
| Backend | - | - | Transport, Service, RegistryClient, Cache, Auth, Session | Бэкенд-компоненты приложения |
| Transport | Backend | Handler, AuthMiddleware | - | HTTP-маршрутизация и middleware |
| Service | Backend | RegistryService, ArtifactService | - | Бизнес-логика приложения |
| RegistryClient | Backend | Client | - | Взаимодействие с реестром артефактов OCI |
| Cache | Backend | Cache, SQLite | - | Кэширование данных в SQLite |
| Auth | Backend | AuthHandler | - | Аутентификация и авторизация |
| Session | Backend | Session, MemoryStore | - | Управление сессиями пользователей (в памяти) |

### 1.2. Классовая диаграмма

```mermaid
classDiagram
    class Node {
        +name: string
        +type: NodeType
        +size: int64
        +children: []Node
    }

    class TagInfo {
        +digest: string
        +size: int64
        +lastUpdated: time.Time
    }

    class Layer {
        +digest: string
        +size: int64
        +compressedSize: int64
    }

    class ArtifactResult {
        +manifest: ManifestResult
        +config: ConfigLayer
        +layers: []Layer
        +filesystem: FSResult
    }

    class ManifestResult {
        +mediaType: string
        +digest: string
        +size: int64
        +config: ConfigLayer
        +layers: []Layer
    }

    class FSNode {
        +name: string
        +path: string
        +size: int64
        +mode: int32
        +type: string
        +children: []FSNode
    }

    class LayerStatItem {
        +digest: string
        +size: int64
        +fileCount: int
        +topFiles: []FileSizeEntry
    }

    class LayerUsageItem {
        +tag: string
        +digest: string
        +size: int64
    }

    class FileSizeEntry {
        +path: string
        +size: int64
    }

    class LayerFileStats {
        +layerDigest: string
        +totalSize: int64
        +fileCount: int
        +files: []FileSizeEntry
    }

    class ConfigLayer {
        +digest: string
        +size: int64
        +mediaType: string
    }

    class FSResult {
        +root: FSNode
        +totalSize: int64
        +fileCount: int
    }

    class LayersUsageResult {
        +layers: []LayerUsageItem
        +totalSize: int64
    }

    class LayersResult {
        +layers: []Layer
        +totalSize: int64
    }

    class TreeResult {
        +nodes: []Node
        +totalCount: int
        +hasMore: bool
    }

    class TreeParams {
        +path: string
        +depth: int
        +limit: int
        +offset: int
        +sort: string
        +order: string
    }

    class ArtifactService {
        -cache: Cache
        -logger: Logger
        +GetArtifact(): ArtifactResult
        +GetFilesystem(): FSResult
        +GetFileContent(): FileContentResult
        +GetLayersUsage(): LayersUsageResult
        +GetLayerStats(): LayerStatItem
        +EnsureAndIndexImage()
    }

    class FSView {
        -cache: Cache
        +GetFilesystem(): FSResult
        +GetFileContent(): FileContentResult
        +DownloadFile()
        +GetLayerStats(): LayerStat
    }

    class Cache {
        -db: SQLite
        +GetManifest(): ManifestResult
        +SetManifest()
        +GetLayer(): Layer
        +SetLayer()
        +GetFileEntries(): []FileEntry
        +SetFileEntries()
    }

    class RegistryClient {
        -credentials: Credentials
        -registryURL: string
        +GetManifestDigest(): string
        +GetImageLayers(): ImageInfo
        +GetLayersByDigest(): ImageInfo
        +GetLayersByManifestDigest(): ImageInfo
    }

    class AuthHandler {
        -sessionStore: SessionStore
        -logger: Logger
        +Login(): LoginResponse
        +Logout()
        +Status(): StatusResponse
        +validateCredentials()
    }

    class Handler {
        -registryService: RegistryService
        -artifactService: ArtifactService
        -authHandler: AuthHandler
        +ServeHTTP()
    }

    class Session {
        +id: string
        +userID: string
        +expiresAt: time.Time
        +createdAt: time.Time
    }

    class Config {
        +registryURL: string
        +dbPath: string
        +sessionTimeout: time.Duration
    }

    Node --> TagInfo
    TagInfo --> Layer
    ArtifactResult --> ManifestResult
    ManifestResult --> ConfigLayer
    ManifestResult --> Layer
    FSNode --> FSNode
    LayerStatItem --> FileSizeEntry
    LayerFileStats --> FileSizeEntry
    ArtifactService --> Cache
    ArtifactService --> RegistryClient
    FSView --> Cache
    Cache --> SQLite
    AuthHandler --> Session
    Handler --> ArtifactService
    Handler --> AuthHandler
```

Таблица 2 – спецификация классов

| Имя класса | Пакет | Тип | Степень доступности | Множественность | Сохраняемость | Отношения | Описание |
|------------|-------|-----|---------------------|-----------------|---------------|-----------|----------|
| Node | tree | Сущность | Публичный | 0..* | Не сохраняется | Агрегация с TagInfo | Узел дерева реестра (директория/репозиторий) |
| TagInfo | tree | Сущность | Публичный | 0..* | Не сохраняется | - | Информация о теге изображения |
| Layer | tree | Сущность | Публичный | 0..* | Не сохраняется | - | Слой контейнера OCI |
| ArtifactResult | tree | Сущность | Публичный | 1 | Не сохраняется | Композиция с ManifestResult | Результат запроса артефакта |
| ManifestResult | tree | Сущность | Публичный | 1 | Не сохраняется | Композиция с ConfigLayer, Layer | Манифест OCI изображения |
| FSNode | tree | Сущность | Публичный | 0..* | Не сохраняется | Рекурсивная агрегация | Узел файловой системы артефакта |
| LayerStatItem | tree | Сущность | Публичный | 0..* | Не сохраняется | Агрегация с FileSizeEntry | Статистика по слою |
| LayerUsageItem | tree | Сущность | Публичный | 0..* | Не сохраняется | - | Использование слоя по тегам |
| FileSizeEntry | tree | Сущность | Публичный | 0..* | Не сохраняется | - | Файл с размером |
| LayerFileStats | tree | Сущность | Публичный | 0..* | Не сохраняется | Агрегация с FileSizeEntry | Статистика файлов слоя |
| ConfigLayer | tree | Сущность | Публичный | 1 | Не сохраняется | - | Конфигурационный слой |
| FSResult | tree | Сущность | Публичный | 1 | Не сохраняется | Композиция с FSNode | Результат запроса файловой системы |
| LayersUsageResult | tree | Сущность | Публичный | 1 | Не сохраняется | Агрегация с LayerUsageItem | Результат анализа использования слоёв |
| LayersResult | tree | Сущность | Публичный | 1 | Не сохраняется | Агрегация с Layer | Список слоёв |
| TreeResult | tree | Сущность | Публичный | 1 | Не сохраняется | Агрегация с Node | Результат запроса дерева |
| TreeParams | tree | Параметры | Публичный | 1 | Не сохраняется | - | Параметры запроса дерева |
| ArtifactService | service | Сервис | Публичный | 1 | Не сохраняется | Зависимость от Cache, RegistryClient | Сервис артефактов |
| FSView | fsview | Сервис | Публичный | 1 | Не сохраняется | Зависимость от Cache | Просмотр файловой системы |
| Cache | cache | Сервис | Публичный | 1 | Сохраняется (SQLite) | Зависимость от SQLite | Кэш данных |
| RegistryClient | registry | Клиент | Публичный | 1 | Не сохраняется | - | Клиент OCI реестра |
| AuthHandler | auth | Обработчик | Публичный | 1 | Не сохраняется | Зависимость от Session | Обработчик аутентификации |
| Handler | transport | Обработчик | Публичный | 1 | Не сохраняется | Зависимость от Service, Auth | HTTP обработчик |
| Session | session | Сущность | Публичный | 0..* | Сохраняется (Memory) | - | Сессия пользователя |
| Config | config | Конфигурация | Публичный | 1 | Не сохраняется | - | Конфигурация приложения |

Таблица 3 – спецификация атрибутов

| Класс | Атрибут | Тип | Видимость | Свойства | Описание |
|-------|---------|-----|-----------|----------|----------|
| Node | name | string | Публичный | Not null | Имя узла |
| Node | type | NodeType | Публичный | Not null | Тип узла (directory/repository/artifact) |
| Node | size | int64 | Публичный | Not null | Размер в байтах |
| Node | children | []Node | Публичный | Nullable | Дочерние узлы |
| TagInfo | digest | string | Публичный | Not null, required | Дайджест тега |
| TagInfo | size | int64 | Публичный | Not null | Размер изображения |
| TagInfo | lastUpdated | time.Time | Публичный | Not null | Время последнего обновления |
| Layer | digest | string | Публичный | Not null, required | Дайджест слоя |
| Layer | size | int64 | Публичный | Not null | Размер слоя |
| Layer | compressedSize | int64 | Публичный | Not null | Сжатый размер слоя |
| FSNode | name | string | Публичный | Not null | Имя файла/директории |
| FSNode | path | string | Публичный | Not null | Полный путь |
| FSNode | size | int64 | Публичный | Not null | Размер файла |
| FSNode | mode | int32 | Публичный | Not null | Права доступа |
| FSNode | type | string | Публичный | Not null | Тип (file/directory/symlink) |
| FSNode | children | []FSNode | Публичный | Nullable | Дочерние элементы |
| LayerStatItem | digest | string | Публичный | Not null | Дайджест слоя |
| LayerStatItem | size | int64 | Публичный | Not null | Размер слоя |
| LayerStatItem | fileCount | int | Публичный | Not null | Количество файлов |
| LayerStatItem | topFiles | []FileSizeEntry | Публичный | Nullable | Крупнейшие файлы |
| LayerUsageItem | tag | string | Публичный | Not null | Имя тега |
| LayerUsageItem | digest | string | Публичный | Not null | Дайджест слоя |
| LayerUsageItem | size | int64 | Публичный | Not null | Размер слоя |
| FileSizeEntry | path | string | Публичный | Not null | Путь к файлу |
| FileSizeEntry | size | int64 | Публичный | Not null | Размер файла |
| ArtifactResult | manifest | ManifestResult | Публичный | Not null | Манифест |
| ArtifactResult | config | ConfigLayer | Публичный | Not null | Конфигурация |
| ArtifactResult | layers | []Layer | Публичный | Not null | Слои |
| ArtifactResult | filesystem | FSResult | Публичный | Not null | Файловая система |
| ManifestResult | mediaType | string | Публичный | Not null | Тип медиа |
| ManifestResult | digest | string | Публичный | Not null | Дайджест |
| ManifestResult | size | int64 | Публичный | Not null | Размер |
| ManifestResult | config | ConfigLayer | Публичный | Not null | Конфигурация |
| ManifestResult | layers | []Layer | Публичный | Not null | Слои |
| ConfigLayer | digest | string | Публичный | Not null | Дайджест |
| ConfigLayer | size | int64 | Публичный | Not null | Размер |
| ConfigLayer | mediaType | string | Публичный | Not null | Тип медиа |
| FSResult | root | FSNode | Публичный | Not null | Корневой узел |
| FSResult | totalSize | int64 | Публичный | Not null | Общий размер |
| FSResult | fileCount | int | Публичный | Not null | Количество файлов |
| LayersUsageResult | layers | []LayerUsageItem | Публичный | Not null | Использование слоёв |
| LayersUsageResult | totalSize | int64 | Публичный | Not null | Общий размер |
| LayersResult | layers | []Layer | Публичный | Not null | Слои |
| LayersResult | totalSize | int64 | Публичный | Not null | Общий размер |
| TreeResult | nodes | []Node | Публичный | Not null | Узлы дерева |
| TreeResult | totalCount | int | Публичный | Not null | Общее количество |
| TreeResult | hasMore | bool | Публичный | Not null | Есть ещё данные |
| TreeParams | path | string | Публичный | Nullable | Путь в дереве |
| TreeParams | depth | int | Публичный | Nullable | Глубина |
| TreeParams | limit | int | Публичный | Nullable | Лимит |
| TreeParams | offset | int | Публичный | Nullable | Смещение |
| TreeParams | sort | string | Публичный | Nullable | Сортировка |
| TreeParams | order | string | Публичный | Nullable | Порядок |
| ArtifactService | cache | Cache | Приватный | Not null | Кэш |
| ArtifactService | logger | Logger | Приватный | Not null | Логгер |
| FSView | cache | Cache | Приватный | Not null | Кэш |
| Cache | db | SQLite | Приватный | Not null | База данных SQLite |
| RegistryClient | credentials | Credentials | Приватный | Nullable | Учётные данные |
| RegistryClient | registryURL | string | Приватный | Not null | URL реестра |
| AuthHandler | sessionStore | SessionStore | Приватный | Not null | Хранилище сессий |
| AuthHandler | logger | Logger | Приватный | Not null | Логгер |
| Handler | registryService | RegistryService | Приватный | Not null | Сервис реестра |
| Handler | artifactService | ArtifactService | Приватный | Not null | Сервис артефактов |
| Handler | authHandler | AuthHandler | Приватный | Not null | Обработчик аутентификации |
| Session | id | string | Публичный | Not null | Идентификатор сессии |
| Session | userID | string | Публичный | Not null | Идентификатор пользователя |
| Session | expiresAt | time.Time | Публичный | Not null | Время истечения |
| Session | createdAt | time.Time | Публичный | Not null | Время создания |
| Config | registryURL | string | Публичный | Not null | URL реестра |
| Config | dbPath | string | Публичный | Not null | Путь к БД |
| Config | sessionTimeout | time.Duration | Публичный | Not null | Тайм-аут сессии |

Таблица 4 – спецификация операций

| Класс | Имя | Возвращает | Параметры | Видимость | Классификация | Свойства | Описание |
|-------|-----|------------|-----------|-----------|---------------|----------|----------|
| ArtifactService | GetArtifact | ArtifactResult | repo, tag | Публичный | Селектор | Функция | Получение данных артефакта |
| ArtifactService | GetFilesystem | FSResult | repo, tag, ref | Публичный | Селектор | Функция | Получение файловой системы |
| ArtifactService | GetFileContent | FileContentResult | repo, tag, path | Публичный | Селектор | Функция | Получение содержимого файла |
| ArtifactService | GetLayersUsage | LayersUsageResult | repo | Публичный | Селектор | Функция | Анализ использования слоёв |
| ArtifactService | GetLayerStats | LayerStatItem | repo, digest | Публичный | Селектор | Функция | Статистика по слою |
| ArtifactService | EnsureAndIndexImage | void | repo, tag | Публичный | Модификатор | Процедура | Индексация изображения |
| FSView | GetFilesystem | FSResult | repo, tag, ref | Публичный | Селектор | Функция | Получение файловой системы |
| FSView | GetFileContent | FileContentResult | repo, tag, path | Публичный | Селектор | Функция | Получение содержимого файла |
| FSView | DownloadFile | void | repo, tag, path | Публичный | Модификатор | Процедура | Скачивание файла |
| FSView | GetLayerStats | LayerStatItem | repo, digest | Публичный | Селектор | Функция | Статистика по слою |
| Cache | GetManifest | ManifestResult | repo, digest | Публичный | Селектор | Функция | Получение манифеста из кэша |
| Cache | SetManifest | void | repo, digest, manifest | Публичный | Модификатор | Процедура | Сохранение манифеста в кэш |
| Cache | GetLayer | Layer | repo, digest | Публичный | Селектор | Функция | Получение слоя из кэша |
| Cache | SetLayer | void | repo, digest, layer | Публичный | Модификатор | Процедура | Сохранение слоя в кэш |
| Cache | GetFileEntries | []FileEntry | repo, digest | Публичный | Селектор | Функция | Получение файлов из кэша |
| Cache | SetFileEntries | void | repo, digest, entries | Публичный | Модификатор | Процедура | Сохранение файлов в кэш |
| RegistryClient | GetManifestDigest | string | repo, tag | Публичный | Селектор | Функция | Получение дайджеста манифеста |
| RegistryClient | GetImageLayers | ImageInfo | repo, tag | Публичный | Селектор | Функция | Получение слоёв изображения |
| RegistryClient | GetLayersByDigest | ImageInfo | repo, digest | Публичный | Селектор | Функция | Получение слоёв по дайджесту |
| RegistryClient | GetLayersByManifestDigest | ImageInfo | repo, digest | Публичный | Селектор | Функция | Получение слоёв по дайджесту манифеста |
| AuthHandler | Login | LoginResponse | credentials | Публичный | Модификатор | Функция | Авторизация пользователя |
| AuthHandler | Logout | void | sessionID | Публичный | Модификатор | Процедура | Выход из системы |
| AuthHandler | Status | StatusResponse | sessionID | Публичный | Селектор | Функция | Проверка статуса сессии |
| AuthHandler | validateCredentials | bool | credentials | Приватный | Селектор | Функция | Валидация учётных данных |
| Handler | ServeHTTP | void | w, r | Публичный | Модификатор | Процедура | Обработка HTTP запросов |

### 1.3. Диаграмма объектов

```mermaid
graph TD
    subgraph Registry["Внешний OCI реестр"]
        R1[RegistryClient]
    end

    subgraph Repository["Репозиторий"]
        REPO1[Repository: nginx]
        REPO2[Repository: redis]
    end

    subgraph Tags["Теги"]
        TAG1[TagInfo: latest]
        TAG2[TagInfo: 1.25]
        TAG3[TagInfo: 7.0]
    end

    subgraph Manifests["Манифесты"]
        M1[ManifestResult: sha256:abc123...]
        M2[ManifestResult: sha256:def456...]
    end

    subgraph Config["Конфигурация"]
        C1[ConfigLayer: sha256:789abc...]
    end

    subgraph Layers["Слои"]
        L1[Layer: sha256:111aaa...]
        L2[Layer: sha256:222bbb...]
        L3[Layer: sha256:333ccc...]
    end

    subgraph Filesystem["Файловая система"]
        FS1[FSNode: /]
        FS2[FSNode: /etc]
        FS3[FSNode: /var]
        FS4[FSNode: /etc/nginx]
        FS5[FSNode: /var/log]
    end

    subgraph LayerStats["Статистика слоёв"]
        LS1[LayerStatItem: sha256:111aaa...]
        LS2[LayerStatItem: sha256:222bbb...]
    end

    subgraph LayerUsage["Использование слоёв"]
        LU1[LayerUsageItem: latest]
        LU2[LayerUsageItem: 1.25]
    end

    R1 --> REPO1
    R1 --> REPO2
    REPO1 --> TAG1
    REPO1 --> TAG2
    REPO2 --> TAG3
    TAG1 --> M1
    TAG2 --> M1
    TAG3 --> M2
    M1 --> C1
    M1 --> L1
    M1 --> L2
    M2 --> C1
    M2 --> L3
    L1 --> FS1
    FS1 --> FS2
    FS1 --> FS3
    FS2 --> FS4
    FS3 --> FS5
    L1 --> LS1
    L2 --> LS2
    L1 --> LU1
    L1 --> LU2
    L2 --> LU1
    L2 --> LU2
```

Таблица 5 – спецификация объектов

| Имя объекта | Класс | Описание |
|-------------|-------|----------|
| RegistryClient | RegistryClient | Клиент для взаимодействия с OCI реестром |
| Repository: nginx | Node | Репозиторий nginx в реестре |
| Repository: redis | Node | Репозиторий redis в реестре |
| TagInfo: latest | TagInfo | Тег latest для nginx |
| TagInfo: 1.25 | TagInfo | Тег 1.25 для nginx |
| TagInfo: 7.0 | TagInfo | Тег 7.0 для redis |
| ManifestResult: sha256:abc123... | ManifestResult | Манифест изображения nginx:latest |
| ManifestResult: sha256:def456... | ManifestResult | Манифест изображения redis:7.0 |
| ConfigLayer: sha256:789abc... | ConfigLayer | Конфигурационный слой |
| Layer: sha256:111aaa... | Layer | Слой 1 изображения |
| Layer: sha256:222bbb... | Layer | Слой 2 изображения |
| Layer: sha256:333ccc... | Layer | Слой 3 изображения |
| FSNode: / | FSNode | Корневой каталог файловой системы |
| FSNode: /etc | FSNode | Каталог /etc |
| FSNode: /var | FSNode | Каталог /var |
| FSNode: /etc/nginx | FSNode | Каталог /etc/nginx |
| FSNode: /var/log | FSNode | Каталог /var/log |
| LayerStatItem: sha256:111aaa... | LayerStatItem | Статистика слоя 1 |
| LayerStatItem: sha256:222bbb... | LayerStatItem | Статистика слоя 2 |
| LayerUsageItem: latest | LayerUsageItem | Использование слоёв в теге latest |
| LayerUsageItem: 1.25 | LayerUsageItem | Использование слоёв в теге 1.25 |

## 2. Динамические модели

### 2.1. Диаграмма кооперации (сценарий S1: Навигация по дереву)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as TreePage (Boundary)
    participant H as Handler (Control)
    participant RS as RegistryService (Control)
    participant RC as RegistryClient (Entity)
    participant C as Cache (Entity)

    P->>UI: Выбор директории в дереве
    UI->>H: GET /api/v1/tree?path=...
    H->>RS: GetTree(params)
    RS->>C: GetCachedTree(path)
    alt Кэш есть
        C-->>RS: TreeResult
    else Кэш отсутствует
        RS->>RC: ListRepositories(path)
        RC-->>RS: []Repository
        RS->>C: SetCachedTree(path, result)
    end
    RS-->>H: TreeResult
    H-->>UI: JSON Response
    UI-->>P: Отображение дерева
```

Таблица 6 – спецификация диаграммы кооперации (S1)

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 6 |
| Количество связей (сообщений) | 10 |
| Топология | Линейная через RegistryService |
| Описание | Диаграмма отражает процесс навигации по дереву реестра с кэшированием |

### 2.2. Диаграмма кооперации (сценарий S2: Просмотр артефакта)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as ArtifactPage (Boundary)
    participant H as Handler (Control)
    participant AS as ArtifactService (Control)
    participant RC as RegistryClient (Entity)
    participant C as Cache (Entity)

    P->>UI: Выбор тега артефакта
    UI->>H: GET /api/v1/artifact/{repo}/{tag}
    H->>AS: GetArtifact(repo, tag)
    AS->>C: GetCachedArtifact(repo, tag)
    alt Кэш есть
        C-->>AS: ArtifactResult
    else Кэш отсутствует
        AS->>RC: GetManifest(repo, tag)
        RC-->>AS: ManifestResult
        AS->>RC: GetLayers(repo, manifest)
        RC-->>AS: []Layer
        AS->>C: SetCachedArtifact(repo, tag, result)
    end
    AS-->>H: ArtifactResult
    H-->>UI: JSON Response
    UI-->>P: Отображение артефакта
```

Таблица 7 – спецификация диаграммы кооперации (S2)

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 6 |
| Количество связей (сообщений) | 11 |
| Топология | Линейная через ArtifactService |
| Описание | Диаграмма отражает процесс получения данных артефакта с кэшированием |

### 2.3. Диаграмма кооперации (сценарий S3: Аналитика слоёв)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as ArtifactPage (Boundary)
    participant H as Handler (Control)
    participant AS as ArtifactService (Control)
    participant C as Cache (Entity)

    P->>UI: Выбор вкладки "Слои × Теги"
    UI->>H: GET /api/v1/artifact/{repo}/layers-usage
    H->>AS: GetLayersUsage(repo)
    AS->>C: GetCachedLayersUsage(repo)
    alt Кэш есть
        C-->>AS: LayersUsageResult
    else Кэш отсутствует
        AS->>AS: ComputeLayersUsage(repo)
        AS->>C: SetCachedLayersUsage(repo, result)
    end
    AS-->>H: LayersUsageResult
    H-->>UI: JSON Response
    UI-->>P: Отображение аналитики
```

Таблица 8 – спецификация диаграммы кооперации (S3)

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 5 |
| Количество связей (сообщений) | 8 |
| Топология | Линейная через ArtifactService |
| Описание | Диаграмма отражает процесс анализа использования слоёв по тегам |

### 2.4. Диаграмма кооперации (сценарий S4: Аутентификация)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as LoginPage (Boundary)
    participant H as Handler (Control)
    participant AH as AuthHandler (Control)
    participant S as Session (Entity)
    participant RC as RegistryClient (Entity)

    P->>UI: Ввод логина и пароля
    UI->>H: POST /auth/login
    H->>AH: Login(credentials)
    AH->>RC: ValidateCredentials(credentials)
    RC-->>AH: true/false
    alt Успешно
        AH->>S: CreateSession(userID)
        S-->>AH: sessionID
        AH-->>H: LoginResponse{sessionID}
    else Ошибка
        AH-->>H: LoginResponse{error}
    end
    H-->>UI: JSON Response
    UI-->>P: Результат авторизации
```

Таблица 9 – спецификация диаграммы кооперации (S4)

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 6 |
| Количество связей (сообщений) | 9 |
| Топология | Линейная через AuthHandler |
| Описание | Диаграмма отражает процесс аутентификации пользователя |

### 2.5. Диаграмма последовательности (сценарий S1: Навигация по дереву)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as TreePage
    participant H as Handler
    participant RS as RegistryService
    participant RC as RegistryClient
    participant C as Cache

    P->>UI: showTree(path)
    UI->>H: GET /api/v1/tree?path=...
    H->>RS: GetTree(params)
    RS->>C: GetCachedTree(path)
    alt Кэш есть
        C-->>RS: TreeResult
    else Кэш отсутствует
        RS->>RC: ListRepositories(path)
        RC-->>RS: []Repository
        RS->>C: SetCachedTree(path, result)
    end
    RS-->>H: TreeResult
    H-->>UI: showTreeResult(result)
    UI-->>P: Отображение дерева
```

Таблица 10 – спецификация объектов (S1)

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | showTree | Запрос на отображение дерева |
| TreePage | Boundary | GET /api/v1/tree | Страница дерева |
| Handler | Control | GetTree | HTTP обработчик |
| RegistryService | Control | GetCachedTree, ListRepositories, SetCachedTree | Сервис реестра |
| RegistryClient | Entity | ListRepositories | Клиент реестра |
| Cache | Entity | GetCachedTree, SetCachedTree | Кэш данных |

Таблица 11 – спецификация сообщений (S1)

| № | Операция | Возврат | Параметры | Тип | Отправитель | Получатель | Описание |
|---|----------|---------|-----------|-----|-------------|-------------|----------|
| 1 | showTree | void | path | call | Пользователь | TreePage | Запрос дерева |
| 2 | GET /api/v1/tree | TreeResult | path, limit, offset | call | TreePage | Handler | HTTP запрос |
| 3 | GetTree | TreeResult | params | call | Handler | RegistryService | Вызов сервиса |
| 4 | GetCachedTree | TreeResult | path | call | RegistryService | Cache | Проверка кэша |
| 5 | ListRepositories | []Repository | path | call | RegistryService | RegistryClient | Запрос к реестру |
| 6 | Возврат | []Repository | - | return | RegistryClient | RegistryService | Возврат данных |
| 7 | SetCachedTree | void | path, result | call | RegistryService | Cache | Сохранение в кэш |
| 8 | Возврат | TreeResult | - | return | Cache | RegistryService | Подтверждение |
| 9 | Возврат | TreeResult | - | return | RegistryService | Handler | Возврат результата |
| 10 | showTreeResult | void | result | return | Handler | TreePage | Отображение результата |

### 2.6. Диаграмма последовательности (сценарий S2: Просмотр артефакта)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as ArtifactPage
    participant H as Handler
    participant AS as ArtifactService
    participant RC as RegistryClient
    participant C as Cache

    P->>UI: showArtifact(repo, tag)
    UI->>H: GET /api/v1/artifact/{repo}/{tag}
    H->>AS: GetArtifact(repo, tag)
    AS->>C: GetCachedArtifact(repo, tag)
    alt Кэш есть
        C-->>AS: ArtifactResult
    else Кэш отсутствует
        AS->>RC: GetManifest(repo, tag)
        RC-->>AS: ManifestResult
        AS->>RC: GetLayers(repo, manifest)
        RC-->>AS: []Layer
        AS->>C: SetCachedArtifact(repo, tag, result)
    end
    AS-->>H: ArtifactResult
    H-->>UI: showArtifactResult(result)
    UI-->>P: Отображение артефакта
```

Таблица 12 – спецификация объектов (S2)

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | showArtifact | Запрос на отображение артефакта |
| ArtifactPage | Boundary | GET /api/v1/artifact/{repo}/{tag} | Страница артефакта |
| Handler | Control | GetArtifact | HTTP обработчик |
| ArtifactService | Control | GetCachedArtifact, GetManifest, GetLayers, SetCachedArtifact | Сервис артефактов |
| RegistryClient | Entity | GetManifest, GetLayers | Клиент реестра |
| Cache | Entity | GetCachedArtifact, SetCachedArtifact | Кэш данных |

Таблица 13 – спецификация сообщений (S2)

| № | Операция | Возврат | Параметры | Тип | Отправитель | Получатель | Описание |
|---|----------|---------|-----------|-----|-------------|-------------|----------|
| 1 | showArtifact | void | repo, tag | call | Пользователь | ArtifactPage | Запрос артефакта |
| 2 | GET /api/v1/artifact | ArtifactResult | repo, tag | call | ArtifactPage | Handler | HTTP запрос |
| 3 | GetArtifact | ArtifactResult | repo, tag | call | Handler | ArtifactService | Вызов сервиса |
| 4 | GetCachedArtifact | ArtifactResult | repo, tag | call | ArtifactService | Cache | Проверка кэша |
| 5 | GetManifest | ManifestResult | repo, tag | call | ArtifactService | RegistryClient | Запрос манифеста |
| 6 | Возврат | ManifestResult | - | return | RegistryClient | ArtifactService | Возврат манифеста |
| 7 | GetLayers | []Layer | repo, manifest | call | ArtifactService | RegistryClient | Запрос слоёв |
| 8 | Возврат | []Layer | - | return | RegistryClient | ArtifactService | Возврат слоёв |
| 9 | SetCachedArtifact | void | repo, tag, result | call | ArtifactService | Cache | Сохранение в кэш |
| 10 | Возврат | ArtifactResult | - | return | Cache | ArtifactService | Подтверждение |
| 11 | Возврат | ArtifactResult | - | return | ArtifactService | Handler | Возврат результата |
| 12 | showArtifactResult | void | result | return | Handler | ArtifactPage | Отображение результата |

### 2.7. Диаграмма последовательности (сценарий S3: Аналитика слоёв)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as ArtifactPage
    participant H as Handler
    participant AS as ArtifactService
    participant C as Cache

    P->>UI: showLayersUsage(repo)
    UI->>H: GET /api/v1/artifact/{repo}/layers-usage
    H->>AS: GetLayersUsage(repo)
    AS->>C: GetCachedLayersUsage(repo)
    alt Кэш есть
        C-->>AS: LayersUsageResult
    else Кэш отсутствует
        AS->>AS: ComputeLayersUsage(repo)
        AS->>C: SetCachedLayersUsage(repo, result)
    end
    AS-->>H: LayersUsageResult
    H-->>UI: showLayersUsageResult(result)
    UI-->>P: Отображение аналитики
```

Таблица 14 – спецификация объектов (S3)

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | showLayersUsage | Запрос аналитики слоёв |
| ArtifactPage | Boundary | GET /api/v1/artifact/{repo}/layers-usage | Страница аналитики |
| Handler | Control | GetLayersUsage | HTTP обработчик |
| ArtifactService | Control | GetCachedLayersUsage, ComputeLayersUsage, SetCachedLayersUsage | Сервис артефактов |
| Cache | Entity | GetCachedLayersUsage, SetCachedLayersUsage | Кэш данных |

Таблица 15 – спецификация сообщений (S3)

| № | Операция | Возврат | Параметры | Тип | Отправитель | Получатель | Описание |
|---|----------|---------|-----------|-----|-------------|-------------|----------|
| 1 | showLayersUsage | void | repo | call | Пользователь | ArtifactPage | Запрос аналитики |
| 2 | GET /api/v1/artifact/{repo}/layers-usage | LayersUsageResult | repo | call | ArtifactPage | Handler | HTTP запрос |
| 3 | GetLayersUsage | LayersUsageResult | repo | call | Handler | ArtifactService | Вызов сервиса |
| 4 | GetCachedLayersUsage | LayersUsageResult | repo | call | ArtifactService | Cache | Проверка кэша |
| 5 | ComputeLayersUsage | LayersUsageResult | repo | call | ArtifactService | ArtifactService | Вычисление аналитики |
| 6 | SetCachedLayersUsage | void | repo, result | call | ArtifactService | Cache | Сохранение в кэш |
| 7 | Возврат | LayersUsageResult | - | return | Cache | ArtifactService | Подтверждение |
| 8 | Возврат | LayersUsageResult | - | return | ArtifactService | Handler | Возврат результата |
| 9 | showLayersUsageResult | void | result | return | Handler | ArtifactPage | Отображение результата |

### 2.8. Диаграмма последовательности (сценарий S4: Аутентификация)

```mermaid
sequenceDiagram
    participant P as Пользователь
    participant UI as LoginPage
    participant H as Handler
    participant AH as AuthHandler
    participant S as Session
    participant RC as RegistryClient

    P->>UI: inputCredentials(login, password)
    UI->>H: POST /auth/login
    H->>AH: Login(credentials)
    AH->>RC: ValidateCredentials(credentials)
    RC-->>AH: true/false
    alt Успешно
        AH->>S: CreateSession(userID)
        S-->>AH: sessionID
        AH-->>H: LoginResponse{sessionID}
    else Ошибка
        AH-->>H: LoginResponse{error}
    end
    H-->>UI: showResult(result)
    UI-->>P: Результат авторизации
```

Таблица 16 – спецификация объектов (S4)

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | inputCredentials | Ввод учётных данных |
| LoginPage | Boundary | POST /auth/login | Страница авторизации |
| Handler | Control | Login | HTTP обработчик |
| AuthHandler | Control | ValidateCredentials, CreateSession | Обработчик аутентификации |
| Session | Entity | CreateSession | Сессия пользователя |
| RegistryClient | Entity | ValidateCredentials | Клиент реестра |

Таблица 17 – спецификация сообщений (S4)

| № | Операция | Возврат | Параметры | Тип | Отправитель | Получатель | Описание |
|---|----------|---------|-----------|-----|-------------|-------------|----------|
| 1 | inputCredentials | void | login, password | call | Пользователь | LoginPage | Ввод данных |
| 2 | POST /auth/login | LoginResponse | credentials | call | LoginPage | Handler | HTTP запрос |
| 3 | Login | LoginResponse | credentials | call | Handler | AuthHandler | Вызов обработчика |
| 4 | ValidateCredentials | bool | credentials | call | AuthHandler | RegistryClient | Валидация данных |
| 5 | Возврат | bool | - | return | RegistryClient | AuthHandler | Результат валидации |
| 6 | CreateSession | sessionID | userID | call | AuthHandler | Session | Создание сессии |
| 7 | Возврат | sessionID | - | return | Session | AuthHandler | Возврат ID сессии |
| 8 | Возврат | LoginResponse | - | return | AuthHandler | Handler | Возврат результата |
| 9 | showResult | void | result | return | Handler | LoginPage | Отображение результата |

### 2.9. Диаграмма состояний (сессия пользователя)

```mermaid
stateDiagram-v2
    [*] --> Анонимный
    Анонимный --> Авторизуется: Ввод учётных данных
    Авторизуется --> Авторизован: Успешная авторизация
    Авторизуется --> Анонимный: Ошибка авторизации
    Авторизован --> ПросматриваетДерево: Навигация по дереву
    Авторизован --> ПросматриваетАртефакт: Просмотр артефакта
    Авторизован --> АнализируетСлои: Анализ слоёв
    ПросматриваетДерево --> Авторизован: Возврат
    ПросматриваетАртефакт --> Авторизован: Возврат
    АнализируетСлои --> Авторизован: Возврат
    Авторизован --> Анонимный: Выход из системы
    Анонимный --> [*]
```

Таблица 18 – спецификация диаграммы состояний (сессия)

| Показатель | Значение |
|------------|----------|
| Количество состояний | 5 |
| Количество переходов | 10 |
| Начальное состояние | Анонимный |
| Конечное состояние | Анонимный |
| Описание | Диаграмма отражает жизненный цикл сессии пользователя от анонимного доступа до авторизации и выхода |

### 2.10. Диаграмма состояний (кэш)

```mermaid
stateDiagram-v2
    [*] --> Пустой
    Пустой --> Загружается: Запрос данных
    Загружается --> Заполненный: Данные загружены
    Загружается --> Ошибка: Ошибка загрузки
    Заполненный --> Используется: Чтение данных
    Заполненный --> Обновляется: Запись данных
    Используется --> Заполненный: Данные прочитаны
    Обновляется --> Заполненный: Данные обновлены
    Ошибка --> Пустой: Повторная попытка
    Заполненный --> Пустой: Истечение времени жизни
    Пустой --> [*]
```

Таблица 19 – спецификация диаграммы состояний (кэш)

| Показатель | Значение |
|------------|----------|
| Количество состояний | 4 |
| Количество переходов | 8 |
| Начальное состояние | Пустой |
| Конечное состояние | Пустой |
| Описание | Диаграмма отражает жизненный цикл записей в кэше от загрузки до истечения времени жизни |

### 2.11. Диаграмма активности (навигация по дереву)

```mermaid
flowchart TD
    A([Начало]) --> B[Получение запроса на дерево]
    B --> C{Проверка кэша}
    C -->|Есть в кэше| D[Получение данных из кэша]
    C -->|Нет в кэше| E[Запрос к OCI реестру]
    E --> F[Получение списка репозиториев]
    F --> G[Фильтрация и сортировка]
    G --> H[Сохранение в кэш]
    D --> I[Формирование JSON ответа]
    H --> I
    I --> J[Отправка ответа клиенту]
    J --> K([Конец])
```

Таблица 20 – спецификация диаграммы активности (навигация)

| Показатель | Значение |
|------------|----------|
| Количество шагов | 9 |
| Количество decision_nodes | 1 |
| Количество параллельных процессов | 0 |
| Описание | Диаграмма отражает процесс обработки запроса на навигацию по дереву реестра с проверкой кэша |

### 2.12. Диаграмма активности (получение артефакта)

```mermaid
flowchart TD
    A([Начало]) --> B[Получение запроса на артефакт]
    B --> C{Проверка кэша}
    C -->|Есть в кэше| D[Получение данных из кэша]
    C -->|Нет в кэше| E[Запрос манифеста у OCI реестра]
    E --> F[Получение манифеста]
    F --> G[Запрос слоёв]
    G --> H[Получение слоёв]
    H --> I[Сборка файловой системы]
    I --> J[Сохранение в кэш]
    D --> K[Формирование JSON ответа]
    J --> K
    K --> L[Отправка ответа клиенту]
    L --> M([Конец])
```

Таблица 21 – спецификация диаграммы активности (артефакт)

| Показатель | Значение |
|------------|----------|
| Количество шагов | 12 |
| Количество decision_nodes | 1 |
| Количество параллельных процессов | 0 |
| Описание | Диаграмма отражает процесс получения данных артефакта с загрузкой манифеста и слоёв |

### 2.13. Диаграмма активности (авторизация)

```mermaid
flowchart TD
    A([Начало]) --> B[Получение учётных данных]
    B --> C{Валидация данных}
    C -->|Невалидные| D[Возврат ошибки]
    D --> E([Конец])
    C -->|Валидные| F{Проверка в реестре}
    F -->|Ошибка реестра| G[Возврат ошибки]
    G --> E
    F -->|Успешно| H[Создание сессии]
    H --> I[Сохранение сессии в памяти]
    I --> J[Возврат sessionID]
    J --> K([Конец])
```

Таблица 22 – спецификация диаграммы активности (авторизация)

| Показатель | Значение |
|------------|----------|
| Количество шагов | 9 |
| Количество decision_nodes | 2 |
| Количество параллельных процессов | 0 |
| Описание | Диаграмма отражает процесс аутентификации пользователя с валидацией данных и созданием сессии |

## 3. Модели реализации

### 3.1. Конфигурация аппаратных и программных средств

Аппаратные средства:
- Рабочая станция пользователя: ПК/ноутбук с процессором от 2 ядер, оперативной памятью от 4 ГБ, SSD-накопителем от 50 ГБ
- Сетевая инфраструктура: подключение к сети интернет

Операционная система:
- Клиент: не зависит от ОС, требуется современный браузер (Chrome, Firefox, Edge, Safari)

Инструментальная система программирования:
- Бэкенд: Язык Go, среда разработки — GoLand/VS Code
- Фронтенд: TypeScript + React, среда разработки — VS Code
- База данных: SQLite (встроенная)
- Хранилище сессий: In-memory (внутри процесса)

### 3.2. Диаграмма распределения

```mermaid
graph TD
    subgraph Node1["Рабочая станция пользователя"]
        Component1["Веб-браузер"]
        Component2["Go сервер"]
        Component3["SQLite (index.db)"]
        Component2 --> Component3
    end

    subgraph Node2["Внешний OCI реестр"]
        Component5["Любой OCI совместимый реестр"]
    end

    Node1 -- "HTTP/HTTPS" --> Node2
```

Таблица 23 – спецификация узлов

| Название | Тип | Аппаратные средства | Программные средства | Список компонентов | Связи | Описание |
|----------|-----|---------------------|----------------------|-------------------|-------|----------|
| Рабочая станция пользователя | Локальный сервер | ПК/ноутбук | Go, SQLite | Go сервер, SQLite | HTTP/HTTPS к внешнему реестру | Локальный сервер OCI Registry Viewer |
| Внешний OCI реестр | Удалённый сервер | Сервер | Любой OCI совместимый реестр | Реестр | HTTP/HTTPS от рабочей станции | Внешний OCI реестр для хранения артефактов (ZOT, Docker Registry, Harbor, ECR, GCR и др.) |

Таблица 24 – спецификация связей

| Название | Тип | Аппаратные средства | Программная среда | Связываемые узлы | Описание |
|----------|-----|---------------------|-------------------|------------------|----------|
| HTTP/HTTPS соединение | HTTP/HTTPS | Сетевые адаптеры | HTTP клиент Go | Рабочая станция → Реестр | Соединение для получения данных из OCI реестра |
| localhost соединение | HTTP | Внутренняя шина | HTTP клиент браузера | Браузер → Go сервер | Соединение для работы с веб-интерфейсом |

### 3.3. Диаграмма компонентов

```mermaid
graph TD
    subgraph Frontend["Фронтенд"]
        App["React App"]
        TreePage["TreePage"]
        ArtifactPage["ArtifactPage"]
        TreeView["TreeView"]
        ArtifactView["ArtifactView"]
        LayerStats["LayerStats"]
        App --> TreePage
        App --> ArtifactPage
        TreePage --> TreeView
        ArtifactPage --> ArtifactView
        ArtifactPage --> LayerStats
    end

    subgraph Backend["Бэкенд"]
        main["main.go"]
        handler["handler.go"]
        registryService["registry_service.go"]
        artifactService["artifact_service.go"]
        registryClient["client.go"]
        cache["cache.go"]
        auth["auth.go"]
        session["session.go"]
        main --> handler
        handler --> registryService
        handler --> artifactService
        handler --> auth
        registryService --> registryClient
        registryService --> cache
        artifactService --> registryClient
        artifactService --> cache
        auth --> session
    end

    subgraph Storage["Хранилище"]
        SQLite["SQLite (index.db)"]
    end

    Frontend --> Backend
    Backend --> Storage
    Backend --> Registry["Внешний OCI реестр"]
```

Таблица 25 – спецификация компонентов

| Название | Тип | Классы, операции | Связи с другими компонентами | Узел размещения | Описание |
|----------|-----|------------------|------------------------------|-----------------|----------|
| React App | Фронтенд | App, TreePage, ArtifactPage | HTTP запросы к Backend | Рабочая станция | Веб-интерфейс приложения |
| main.go | Точка входа | main() | Инициализация Handler | Рабочая станция | Точка входа Go сервера |
| handler.go | HTTP обработчик | ServeHTTP() | Вызов сервисов | Рабочая станция | Маршрутизация HTTP запросов |
| registry_service.go | Сервис | GetTree() | Вызов RegistryClient, Cache | Рабочая станция | Сервис навигации по дереву |
| artifact_service.go | Сервис | GetArtifact(), GetFilesystem(), GetLayersUsage() | Вызов RegistryClient, Cache | Рабочая станция | Сервис артефактов |
| client.go | Клиент | GetManifestDigest(), GetImageLayers() | Взаимодействие с OCI реестром | Рабочая станция | Клиент OCI реестра |
| cache.go | Кэш | Get(), Set() | Работа с SQLite | Рабочая станция | Менеджер кэша |
| auth.go | Аутентификация | Login(), Logout(), Status() | Работа с Session | Рабочая станция | Обработчик аутентификации |
| session.go | Сессии | Create(), Get(), Delete() | Хранение в памяти | Рабочая станция | Менеджер сессий |
| SQLite | БД | SELECT, INSERT, UPDATE, DELETE | Принимает запросы от cache.go | Рабочая станция | Хранение кэша |

### 3.4. Спецификация тестирования

#### 3.4.1. Unit-тесты

- Тесты RegistryService: GetTree, extractDirectories, extractRepositories
- Тесты ArtifactService: GetArtifact, GetFilesystem, GetLayersUsage, GetLayerStats
- Тесты Cache: GetManifest, SetManifest, GetLayer, SetLayer
- Тесты AuthHandler: Login, Logout, Status, validateCredentials
- Тесты Handler: ServeHTTP, маршрутизация

#### 3.4.2. Интеграционные тесты

- Тест взаимодействия RegistryService с RegistryClient
- Тест взаимодействия ArtifactService с Cache
- Тест взаимодействия AuthHandler с Session
- Тест полного цикла: запрос → обработка → ответ

#### 3.4.3. Тесты производительности

- Тест времени отклика при навигации по дереву
- Тест времени отклика при получении артефакта
- Тест времени отклика при анализе слоёв
- Тест нагрузки на кэш SQLite

### 3.5. Документация

#### 3.5.1. Краткое описание возможностей

OCI Registry Viewer предоставляет возможность:
- Просматривать структуру OCI реестра в виде дерева
- Анализировать артефакты (образы контейнеров)
- Анализировать использование слоёв по тегам
- Просматривать файловую систему артефактов
- Аутентифицироваться в системе

#### 3.5.2. Условия выполнения

Для работы системы требуется:
- Современный веб-браузер
- Подключение к интернету для доступа к OCI реестру
- Локально установленный Go сервер и SQLite

#### 3.5.3. Аварийные ситуации

- Ошибка 401/403: Необходима авторизация
- Ошибка 404: Некорректный путь к репозиторию или тегу
- Ошибка 500: Внутренняя ошибка сервера, обратитесь к администратору
- Ошибка подключения к OCI реестру: Проверьте доступность реестра
