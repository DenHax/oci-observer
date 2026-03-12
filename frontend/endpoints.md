### Реализованные API эндпоинты

#### 1. Получение дерева репозиториев (корневой уровень)

**Эндпоинт**: `GET /api/v1/tree`

**Query параметры**:
| Параметр | Тип | Обязательный | Значение по умолчанию | Описание |
|----------|-----|--------------|----------------------|----------|
| page | int | Нет | 1 | Номер страницы |
| page_size | int | Нет | 20 (max: 100) | Количество элементов на странице |

**Пример запроса**:

```
GET /api/v1/tree?page=1&page_size=20
```

**Ответ**:

```json
{
  "nodes": [
    {
      "name": "nixos",
      "type": "directory",
      "path": "nixos",
      "level": 0,
      "repo_count": 1,
      "size": 143374000,
      "size_human": "143.4 MB"
    },
    {
      "name": "whoami",
      "type": "repository",
      "path": "whoami",
      "level": 0,
      "tags": [
        {
          "name": "latest",
          "digest": "sha256:abc123def456..."
        }
      ],
      "size": 3145728,
      "size_human": "3.0 MB"
    }
  ],
  "total_count": 2,
  "page": 1,
  "page_size": 20,
  "has_next": false
}
```

**Описание полей**:

- `name` - название директории или репозитория
- `type` - тип: "directory" или "repository"
- `path` - полный путь для запроса потомков
- `level` - уровень вложенности (0 = корень)
- `repo_count` - количество репозиториев (только для директорий)
- `tags` - список тегов с digest (только для репозиториев)
  - `name` - название тега
  - `digest` - digest манифеста (sha256:...)
- `size` - размер в байтах
- `size_human` - размер в читаемом формате

---

#### 2. Получение потомков по родителю

**Эндпоинт**: `GET /api/v1/tree/{path}`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| path | string | Да | Путь к родительской директории |

**Query параметры**:
| Параметр | Тип | Обязательный | Значение по умолчанию | Описание |
|----------|-----|--------------|----------------------|----------|
| page | int | Нет | 1 | Номер страницы |
| page_size | int | Нет | 20 (max: 100) | Количество элементов на странице |

**Пример запроса**:

```
GET /api/v1/tree/library?page=1&page_size=10
```

**Ответ**:

```json
{
  "nodes": [
    {
      "name": "alpine",
      "type": "repository",
      "path": "library/alpine",
      "level": 1,
      "tags": [
        {
          "name": "latest",
          "digest": "sha256:abc123..."
        },
        {
          "name": "3.18",
          "digest": "sha256:def456..."
        }
      ],
      "size": 1024000,
      "size_human": "1.0 MB"
    },
    {
      "name": "ubuntu",
      "type": "repository",
      "path": "library/ubuntu",
      "level": 1,
      "tags": [
        {
          "name": "20.04",
          "digest": "sha256:ghi789..."
        },
        {
          "name": "22.04",
          "digest": "sha256:jkl012..."
        }
      ],
      "size": 2048000,
      "size_human": "2.0 MB"
    }
  ],
  "total_count": 2,
  "page": 1,
  "page_size": 10,
  "has_next": false
}
```

---

#### 3. Получение слоёв артефакта по digest

**Эндпоинт**: `GET /api/v1/layers/{digest}`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| digest | string | Да | Digest манифеста (sha256:...) |

**Query параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| platform | string | Нет | Платформа (например, linux/amd64, linux/arm64) |

**Пример запроса**:

```
GET /api/v1/layers/sha256:abc123def456?platform=linux/amd64
```

**Ответ**:

```json
{
  "manifest_digest": "sha256:abc123def456...",
  "architecture": "amd64",
  "os": "linux",
  "layers": [
    {
      "index": 1,
      "digest": "sha256:2ca093bde14115b85c65c56202a1d0df29b9d2c24b7acb6a13be0d9bfb94384f",
      "size": 154112,
      "size_human": "150.5 KB",
      "command": "/bin/sh -c #(nop) ADD file:abc123 in / "
    },
    {
      "index": 2,
      "digest": "sha256:d42b10b95210b16ec8e400f7bd5b127e128a00591ba0fbe2c91ab9f0052075c1",
      "size": 129766,
      "size_human": "126.7 KB",
      "command": "/bin/sh -c echo 'Hello World' > / greeting.txt"
    }
  ],
  "total_size": 3115033,
  "total_size_human": "3.0 MB"
}
```

**Описание полей**:

- `manifest_digest` - digest манифеста (sha256:...)
- `architecture` - архитектура (amd64, arm64, etc.)
- `os` - операционная система (linux, windows, etc.)
- `os_version` - версия ОС (если доступно)
- `layers` - массив слоёв
  - `index` - номер слоя (начиная с 1)
  - `digest` - дайджест слоя (sha256:...)
  - `size` - размер в байтах
  - `size_human` - размер в читаемом формате
  - `command` - команда, которая была выполнена при создании слоя
- `total_size` - общий размер всех слоёв
- `total_size_human` - общий размер в читаемом формате

---

#### 4. Получение манифеста артефакта

**Эндпоинт**: `GET /api/v1/manifest/{repo}/{tag}`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |
| tag | string | Да | Тег образа |

**Пример запроса**:

```
GET /api/v1/manifest/whoami/latest
```

**Ответ**:

```json
{
  "repository": "whoami",
  "tag": "latest",
  "digest": "sha256:abc123def456...",
  "size": 3115033,
  "size_human": "3.0 MB",
  "architecture": "amd64",
  "os": "linux",
  "layer_count": 3
}
```

**Описание полей**:

- `repository` - путь к репозиторию
- `tag` - тег образа
- `digest` - дайджест манифеста (sha256:...)
- `size` - размер в байтах
- `size_human` - размер в читаемом формате
- `architecture` - архитектура (amd64, arm64, etc.)
- `os` - операционная система
- `os_version` - версия ОС (если доступно)
- `layer_count` - количество слоёв

---

#### 5. Аутентификация

**Эндпоинт**: `POST /api/v1/auth/login`

**Request Body**:

```json
{
  "registry": "zot.dhlaptop.duckdns.org",
  "username": "admin",
  "password": "admin"
}
```

**Ответ**:

```json
{
  "session_id": "abc123...",
  "username": "admin",
  "registry": "zot.dhlaptop.duckdns.org",
  "expires_at": 1234567890
}
```

**Эндпоинт**: `GET /api/v1/auth/status`

**Headers**:
| Header | Описание |
|--------|----------|
| X-Session-ID | ID сессии |

**Ответ**:

```json
{
  "authenticated": true,
  "username": "admin",
  "registry": "zot.dhlaptop.duckdns.org",
  "expires_at": 1234567890
}
```

**Эндпоинт**: `POST /api/v1/auth/logout`

**Headers**:
| Header | Описание |
|--------|----------|
| X-Session-ID | ID сессии |

---
