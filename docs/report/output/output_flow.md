# 1. Разработка динамических моделей классового уровня

## 1.1. Диаграмма кооперации, спецификация диаграммы кооперации

Диаграмма кооперации описывает, как именно объекты системы взаимодействуют при выполнении одного сценария. В отличие от диаграммы последовательности, она акцентирует внимание на структуре связей между объектами и нумерации сообщений, отражающих порядок обращения.

### Сценарий S1: Навигация по дереву

Сценарий использования: пользователь выбирает директорию в дереве реестра, система загружает данные из кэша или OCI реестра и возвращает результат.

Диаграмма кооперации процесса навигации по дереву представлена на рисунке 4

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

Рисунок 4 – диаграмма кооперации процесса навигации по дереву

Спецификация диаграммы кооперации процесса навигации по дереву показана в таблице 6

Таблица 6 – спецификация диаграммы кооперации

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 6 |
| Количество связей (сообщений) | 10 |
| Топология | Линейная через RegistryService |
| Описание | Диаграмма отражает процесс навигации по дереву реестра с кэшированием |

### Сценарий S2: Просмотр артефакта

Сценарий использования: пользователь выбирает тег артефакта, система загружает данные из кэша или OCI реестра и возвращает результат.

Диаграмма кооперации процесса просмотра артефакта представлена на рисунке 5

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

Рисунок 5 – диаграмма кооперации процесса просмотра артефакта

Спецификация диаграммы кооперации процесса просмотра артефакта показана в таблице 7

Таблица 7 – спецификация диаграммы кооперации

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 6 |
| Количество связей (сообщений) | 11 |
| Топология | Линейная через ArtifactService |
| Описание | Диаграмма отражает процесс получения данных артефакта с кэшированием |

### Сценарий S3: Аналитика слоёв

Сценарий использования: пользователь выбирает вкладку "Слои × Теги", система анализирует использование слоёв по тегам и возвращает результат.

Диаграмма кооперации процесса аналитики слоёв представлена на рисунке 6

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

Рисунок 6 – диаграмма кооперации процесса аналитики слоёв

Спецификация диаграммы кооперации процесса аналитики слоёв показана в таблице 8

Таблица 8 – спецификация диаграммы кооперации

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 5 |
| Количество связей (сообщений) | 8 |
| Топология | Линейная через ArtifactService |
| Описание | Диаграмма отражает процесс анализа использования слоёв по тегам |

### Сценарий S4: Аутентификация

Сценарий использования: пользователь вводит логин и пароль, система проверяет данные и возвращает результат авторизации.

Диаграмма кооперации процесса аутентификации представлена на рисунке 7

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

Рисунок 7 – диаграмма кооперации процесса аутентификации

Спецификация диаграммы кооперации процесса аутентификации показана в таблице 9

Таблица 9 – спецификация диаграммы кооперации

| Показатель | Значение |
|------------|----------|
| Количество элементов (объектов-прототипов) | 6 |
| Количество связей (сообщений) | 9 |
| Топология | Линейная через AuthHandler |
| Описание | Диаграмма отражает процесс аутентификации пользователя |

## 1.2. Диаграмма последовательности сообщений, спецификация объектов и сообщений

Диаграмма последовательности позволяет показать временную последовательность обмена сообщениями между объектами системы при выполнении конкретного варианта использования. Она хорошо иллюстрирует, какие вызовы происходят, в каком порядке и кто их инициирует.

### Сценарий S1: Навигация по дереву

Диаграмма последовательности сообщений процесса навигации по дереву представлена на рисунке 8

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

Рисунок 8 – диаграмма последовательности сообщений процесса навигации по дереву

Спецификация объектов и сообщений последовательности сообщений процесса навигации по дереву показаны в таблицах 10-11

Таблица 10 – спецификация объектов

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | showTree | Запрос на отображение дерева |
| TreePage | Boundary | GET /api/v1/tree | Страница дерева |
| Handler | Control | GetTree | HTTP обработчик |
| RegistryService | Control | GetCachedTree, ListRepositories, SetCachedTree | Сервис реестра |
| RegistryClient | Entity | ListRepositories | Клиент реестра |
| Cache | Entity | GetCachedTree, SetCachedTree | Кэш данных |

Таблица 11 – спецификация сообщений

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

### Сценарий S2: Просмотр артефакта

Диаграмма последовательности сообщений процесса просмотра артефакта представлена на рисунке 9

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

Рисунок 9 – диаграмма последовательности сообщений процесса просмотра артефакта

Спецификация объектов и сообщений последовательности сообщений процесса просмотра артефакта показаны в таблицах 12-13

Таблица 12 – спецификация объектов

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | showArtifact | Запрос на отображение артефакта |
| ArtifactPage | Boundary | GET /api/v1/artifact/{repo}/{tag} | Страница артефакта |
| Handler | Control | GetArtifact | HTTP обработчик |
| ArtifactService | Control | GetCachedArtifact, GetManifest, GetLayers, SetCachedArtifact | Сервис артефактов |
| RegistryClient | Entity | GetManifest, GetLayers | Клиент реестра |
| Cache | Entity | GetCachedArtifact, SetCachedArtifact | Кэш данных |

Таблица 13 – спецификация сообщений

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

### Сценарий S3: Аналитика слоёв

Диаграмма последовательности сообщений процесса аналитики слоёв представлена на рисунке 10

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

Рисунок 10 – диаграмма последовательности сообщений процесса аналитики слоёв

Спецификация объектов и сообщений последовательности сообщений процесса аналитики слоёв показаны в таблицах 14-15

Таблица 14 – спецификация объектов

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | showLayersUsage | Запрос аналитики слоёв |
| ArtifactPage | Boundary | GET /api/v1/artifact/{repo}/layers-usage | Страница аналитики |
| Handler | Control | GetLayersUsage | HTTP обработчик |
| ArtifactService | Control | GetCachedLayersUsage, ComputeLayersUsage, SetCachedLayersUsage | Сервис артефактов |
| Cache | Entity | GetCachedLayersUsage, SetCachedLayersUsage | Кэш данных |

Таблица 15 – спецификация сообщений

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

### Сценарий S4: Аутентификация

Диаграмма последовательности сообщений процесса аутентификации представлена на рисунке 11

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

Рисунок 11 – диаграмма последовательности сообщений процесса аутентификации

Спецификация объектов и сообщений последовательности сообщений процесса аутентификации показаны в таблицах 16-17

Таблица 16 – спецификация объектов

| Имя объекта | Класс | Инициируемые сообщения | Описание |
|-------------|-------|------------------------|----------|
| Пользователь | Актер | inputCredentials | Ввод учётных данных |
| LoginPage | Boundary | POST /auth/login | Страница авторизации |
| Handler | Control | Login | HTTP обработчик |
| AuthHandler | Control | ValidateCredentials, CreateSession | Обработчик аутентификации |
| Session | Entity | CreateSession | Сессия пользователя |
| RegistryClient | Entity | ValidateCredentials | Клиент реестра |

Таблица 17 – спецификация сообщений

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

## 1.3. Диаграмма состояний классов системы, спецификация состояний и переходов

Диаграмма состояний описывает жизненный цикл одного конкретного класса, фиксируя, какие состояния он может принимать, события, запускающие переходы между состояниями, и действия, выполняемые при входе/выходе из них.

### Сценарий S1: Навигация по дереву

Диаграмма состояний класса RegistryService показана на рисунке 12

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> FetchingTree: getTree()
    FetchingTree --> TreeReady: success
    FetchingTree --> Error: failure
    TreeReady --> idle: returnResult()
    Error --> idle: reset()
```

Рисунок 12 – диаграмма состояний класса RegistryService

Спецификация диаграммы состояний показана в таблице 18

Таблица 18 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>getTree</td>
        <td>Ожидание запроса на навигацию по дереву</td>
    </tr>
    <tr>
        <td>FetchingTree</td>
        <td>Деятельность</td>
        <td>getTree</td>
        <td>success/failure</td>
        <td>Получение данных дерева из кэша или реестра</td>
    </tr>
    <tr>
        <td>TreeReady</td>
        <td>Данные</td>
        <td>success</td>
        <td>returnResult</td>
        <td>Данные дерева готовы к отправке</td>
    </tr>
    <tr>
        <td>Error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Ошибка получения данных дерева</td>
    </tr>
  </tbody>
</table>

### Сценарий S2: Просмотр артефакта

Диаграмма состояний класса ArtifactService показана на рисунке 13

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> LoadingManifest: getArtifact()
    LoadingManifest --> LoadingLayers: manifestLoaded
    LoadingLayers --> ArtifactReady: success
    LoadingLayers --> Error: failure
    ArtifactReady --> idle: returnResult()
    Error --> idle: reset()
```

Рисунок 13 – диаграмма состояний класса ArtifactService

Спецификация диаграммы состояний показана в таблице 19

Таблица 19 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>getArtifact</td>
        <td>Ожидание запроса артефакта</td>
    </tr>
    <tr>
        <td>LoadingManifest</td>
        <td>Деятельность</td>
        <td>getArtifact</td>
        <td>manifestLoaded</td>
        <td>Загрузка манифеста артефакта</td>
    </tr>
    <tr>
        <td>LoadingLayers</td>
        <td>Деятельность</td>
        <td>manifestLoaded</td>
        <td>success/failure</td>
        <td>Загрузка слоёв артефакта</td>
    </tr>
    <tr>
        <td>ArtifactReady</td>
        <td>Данные</td>
        <td>success</td>
        <td>returnResult</td>
        <td>Артефакт готов к отображению</td>
    </tr>
    <tr>
        <td>Error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Ошибка загрузки артефакта</td>
    </tr>
  </tbody>
</table>

### Сценарий S3: Аналитика слоёв

Диаграмма состояний класса ArtifactService показана на рисунке 14

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> ComputingUsage: getLayersUsage()
    ComputingUsage --> UsageReady: success
    ComputingUsage --> Error: failure
    UsageReady --> idle: returnResult()
    Error --> idle: reset()
```

Рисунок 14 – диаграмма состояний класса ArtifactService (аналитика слоёв)

Спецификация диаграммы состояний показана в таблице 20

Таблица 20 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>getLayersUsage</td>
        <td>Ожидание запроса аналитики слоёв</td>
    </tr>
    <tr>
        <td>ComputingUsage</td>
        <td>Деятельность</td>
        <td>getLayersUsage</td>
        <td>success/failure</td>
        <td>Вычисление использования слоёв по тегам</td>
    </tr>
    <tr>
        <td>UsageReady</td>
        <td>Данные</td>
        <td>success</td>
        <td>returnResult</td>
        <td>Результат аналитики готов к отправке</td>
    </tr>
    <tr>
        <td>Error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Ошибка вычисления аналитики слоёв</td>
    </tr>
  </tbody>
</table>

### Сценарий S4: Аутентификация

Диаграмма состояний класса AuthHandler показана на рисунке 15

```mermaid
stateDiagram-v2
    [*] --> idle
    idle --> ValidatingCredentials: login()
    ValidatingCredentials --> Authenticated: success
    ValidatingCredentials --> Error: failure
    Authenticated --> idle: createSession()
    Error --> idle: reset()
```

Рисунок 15 – диаграмма состояний класса AuthHandler

Спецификация диаграммы состояний показана в таблице 21

Таблица 21 – спецификация диаграммы состояний

<table>
  <thead>
    <tr>
        <th>Имя состояния</th>
        <th>Тип</th>
        <th>Входы</th>
        <th>Выходы</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>idle</td>
        <td>Готовность</td>
        <td>-</td>
        <td>login</td>
        <td>Ожидание запроса на аутентификацию</td>
    </tr>
    <tr>
        <td>ValidatingCredentials</td>
        <td>Деятельность</td>
        <td>login</td>
        <td>success/failure</td>
        <td>Проверка учётных данных пользователя</td>
    </tr>
    <tr>
        <td>Authenticated</td>
        <td>Данные</td>
        <td>success</td>
        <td>createSession</td>
        <td>Пользователь успешно аутентифицирован</td>
    </tr>
    <tr>
        <td>Error</td>
        <td>Ошибка</td>
        <td>failure</td>
        <td>showError</td>
        <td>Неверные учётные данные</td>
    </tr>
  </tbody>
</table>

## 1.4. Диаграмма активности

Диаграмма активности описывает алгоритм или поток управления внутри процесса

### Сценарий S1: Навигация по дереву

Диаграмма активности процесса навигации по дереву показана на рисунке 16

```mermaid
graph TD
    Start(( )) --> Receive[Получение запроса пути]
    Receive --> Check[Проверка кэша]
    Check --> Decision{Данные в кэше?}
    Decision -- Да --> Return[Возврат данных из кэша]
    Decision -- Нет --> Fetch[Запрос к OCI реестру]
    Fetch --> Parse[Разбор ответа реестра]
    Parse --> Save[Сохранение в кэш]
    Save --> Return
    Return --> End(( ))
```

Рисунок 16 – диаграмма активности процесса навигации по дереву

Спецификация диаграммы активности показана в таблице 22

Таблица 22 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Получение запроса пути</td>
        <td>-</td>
        <td>Параметры пути</td>
        <td>Получение пути в дереве реестра</td>
    </tr>
    <tr>
        <td>Проверка кэша</td>
        <td>Параметры пути</td>
        <td>Найдено / не найдено</td>
        <td>Поиск данных в кэше SQLite</td>
    </tr>
    <tr>
        <td>Запрос к OCI реестру</td>
        <td>Параметры пути</td>
        <td>Список репозиториев</td>
        <td>Запрос данных из внешнего реестра</td>
    </tr>
    <tr>
        <td>Сохранение в кэш</td>
        <td>Список репозиториев</td>
        <td>Подтверждение</td>
        <td>Сохранение полученных данных в кэш</td>
    </tr>
    <tr>
        <td>Возврат данных из кэша</td>
        <td>Данные</td>
        <td>Результат</td>
        <td>Формирование и отправка результата</td>
    </tr>
  </tbody>
</table>

### Сценарий S2: Просмотр артефакта

Диаграмма активности процесса получения артефакта показана на рисунке 17

```mermaid
graph TD
    Start(( )) --> Receive[Получение запроса артефакта]
    Receive --> Check[Проверка кэша]
    Check --> Decision{Манифест в кэше?}
    Decision -- Да --> GetCached[Получение из кэша]
    Decision -- Нет --> FetchManifest[Запрос манифеста]
    FetchManifest --> FetchLayers[Запрос слоёв]
    FetchLayers --> Build[Сборка файловой системы]
    Build --> Save[Сохранение в кэш]
    GetCached --> Result[Формирование результата]
    Save --> Result
    Result --> End(( ))
```

Рисунок 17 – диаграмма активности процесса получения артефакта

Спецификация диаграммы активности показана в таблице 23

Таблица 23 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Получение запроса артефакта</td>
        <td>-</td>
        <td>repo, tag</td>
        <td>Получение параметров запроса артефакта</td>
    </tr>
    <tr>
        <td>Проверка кэша</td>
        <td>repo, tag</td>
        <td>Найдено / не найдено</td>
        <td>Поиск манифеста и слоёв в кэше</td>
    </tr>
    <tr>
        <td>Запрос манифеста</td>
        <td>repo, tag</td>
        <td>Манифест</td>
        <td>Получение манифеста из OCI реестра</td>
    </tr>
    <tr>
        <td>Запрос слоёв</td>
        <td>Манифест</td>
        <td>Список слоёв</td>
        <td>Получение слоёв артефакта</td>
    </tr>
    <tr>
        <td>Сборка файловой системы</td>
        <td>Список слоёв</td>
        <td>Файловая система</td>
        <td>Сборка виртуальной файловой системы из слоёв</td>
    </tr>
    <tr>
        <td>Формирование результата</td>
        <td>Данные артефакта</td>
        <td>Результат</td>
        <td>Формирование JSON ответа клиенту</td>
    </tr>
  </tbody>
</table>

### Сценарий S3: Аналитика слоёв

Диаграмма активности процесса аналитики слоёв показана на рисунке 18

```mermaid
graph TD
    Start(( )) --> Receive[Получение запроса аналитики]
    Receive --> Check[Проверка кэша]
    Check --> Decision{Результат в кэше?}
    Decision -- Да --> Return[Возврат из кэша]
    Decision -- Нет --> Fetch[Получение тегов репозитория]
    Fetch --> Analyze[Анализ использования слоёв]
    Analyze --> Save[Сохранение в кэш]
    Save --> Return
    Return --> End(( ))
```

Рисунок 18 – диаграмма активности процесса аналитики слоёв

Спецификация диаграммы активности показана в таблице 24

Таблица 24 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Получение запроса аналитики</td>
        <td>-</td>
        <td>repo</td>
        <td>Получение имени репозитория для анализа</td>
    </tr>
    <tr>
        <td>Проверка кэша</td>
        <td>repo</td>
        <td>Найдено / не найдено</td>
        <td>Поиск ранее вычисленной аналитики в кэше</td>
    </tr>
    <tr>
        <td>Получение тегов репозитория</td>
        <td>repo</td>
        <td>Список тегов</td>
        <td>Запрос всех тегов репозитория</td>
    </tr>
    <tr>
        <td>Анализ использования слоёв</td>
        <td>Список тегов</td>
        <td>Матрица слои × теги</td>
        <td>Вычисление использования слоёв по тегам</td>
    </tr>
    <tr>
        <td>Сохранение в кэш</td>
        <td>Результат анализа</td>
        <td>Подтверждение</td>
        <td>Сохранение результатов аналитики</td>
    </tr>
  </tbody>
</table>

### Сценарий S4: Аутентификация

Диаграмма активности процесса аутентификации показана на рисунке 19

```mermaid
graph TD
    Start(( )) --> Receive[Получение учётных данных]
    Receive --> Validate[Валидация данных]
    Validate --> Decision{Данные валидны?}
    Decision -- Нет --> Error[Возврат ошибки]
    Decision -- Да --> CheckRegistry[Проверка в реестре]
    CheckRegistry --> Decision2{Успешно?}
    Decision2 -- Нет --> Error
    Decision2 -- Да --> Create[Создание сессии]
    Create --> Return[Возврат sessionID]
    Return --> End(( ))
    Error --> End
```

Рисунок 19 – диаграмма активности процесса аутентификации

Спецификация диаграммы активности показана в таблице 25

Таблица 25 – спецификация диаграммы активности

<table>
  <thead>
    <tr>
        <th>Действие</th>
        <th>Вход</th>
        <th>Выход</th>
        <th>Описание</th>
    </tr>
  </thead>
  <tbody>
    <tr>
        <td>Получение учётных данных</td>
        <td>-</td>
        <td>login, password</td>
        <td>Ввод логина и пароля пользователем</td>
    </tr>
    <tr>
        <td>Валидация данных</td>
        <td>login, password</td>
        <td>Валидно / не валидно</td>
        <td>Проверка формата и полноты данных</td>
    </tr>
    <tr>
        <td>Проверка в реестре</td>
        <td>login, password</td>
        <td>Успех / ошибка</td>
        <td>Проверка учётных данных в OCI реестре</td>
    </tr>
    <tr>
        <td>Создание сессии</td>
        <td>Успех</td>
        <td>sessionID</td>
        <td>Создание сессии для аутентифицированного пользователя</td>
    </tr>
    <tr>
        <td>Возврат ошибки</td>
        <td>Ошибка</td>
        <td>Сообщение об ошибке</td>
        <td>Возврат сообщения об ошибке аутентификации</td>
    </tr>
  </tbody>
</table>
