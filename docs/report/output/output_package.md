# 1. Разработка концептуальных моделей статического уровня

## 1.1. Диаграмма пакетов и спецификация пакетов

Диаграмма пакетов системы OCI Registry Viewer представлена на рисунке 1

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

Рисунок 1 – диаграмма пакетов OCI Registry Viewer

Спецификация диаграммы пакетов показана в таблице 1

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

## 1.2. Классовая диаграмма системы, спецификации классовой диаграммы, классов, атрибутов, операций, отношений между классами

Классовая диаграмма системы OCI Registry Viewer представлена на рисунке 2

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

Рисунок 2 – классовая диаграмма OCI Registry Viewer

### Спецификация классов

Спецификация классов представлена в таблице 2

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

### Спецификация атрибутов

Спецификация атрибутов представлена в таблице 3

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

### Спецификация операций

Спецификация операций показана в таблице 4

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

### Отношения между классами

Основные типы отношений в системе OCI Registry Viewer:

1. **Композиция**:
   - ArtifactResult → ManifestResult (артефакт содержит манифест)
   - ManifestResult → ConfigLayer (манифест содержит конфигурацию)
   - ManifestResult → Layer (манифест содержит слои)
   - FSResult → FSNode (результат содержит корневой узел)
   - LayerStatItem → FileSizeEntry (статистика содержит файлы)

2. **Агрегация**:
   - Node → TagInfo (узел дерева содержит теги)
   - LayerStatItem → FileSizeEntry (статистика агрегирует файлы)
   - LayersUsageResult → LayerUsageItem (результат агрегирует использование)
   - LayersResult → Layer (результат агрегирует слои)
   - TreeResult → Node (результат агрегирует узлы)

3. **Зависимость**:
   - ArtifactService → Cache (сервис использует кэш)
   - ArtifactService → RegistryClient (сервис использует клиент реестра)
   - FSView → Cache (просмотр использует кэш)
   - AuthHandler → Session (обработчик использует сессии)
   - Handler → ArtifactService (обработчик использует сервис артефактов)
   - Handler → AuthHandler (обработчик использует аутентификацию)
   - Cache → SQLite (кэш использует SQLite)

4. **Рекурсия**:
   - FSNode → FSNode (узел файловой системы содержит дочерние узлы)

## 1.3. Диаграмма объектов и спецификация объектов

Диаграмма объектов системы OCI Registry Viewer представлена на рисунке 3

```mermaid
graph TD
    subgraph Registry["Реестр OCI"]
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

Рисунок 3 – диаграмма объектов OCI Registry Viewer

Спецификация объектов показана в таблице 5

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
