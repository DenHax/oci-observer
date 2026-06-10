### Backend AGENT Guide (Golang, Gorilla Mux, go-containerregistry)

Этот документ описывает правила работы backend-агента: стек технологий, структуру кода, API-черновик, требования к пагинации, фильтрации, сессиям и тестам.

---

### 1. Технологический стек

Общие принципы и стиль кода описаны в `../AGENTS.md`.

- **Язык**: Go (Golang)
- **Web-router**: `github.com/gorilla/mux`
- **OCI Registry клиент**: `github.com/google/go-containerregistry`
- **Кэш и сессии**: Valkey (Redis-совместимый)

---

### 2. Архитектура

Слойный подход: Transport → Services → Repositories/Adapters.

Сущности группировать по доменам:
- `registry` — работа с реестром и деревом репозиториев
- `artifact` — детали артефакта, манифесты, конфигурация
- `fsview` — представление файловой системы артефакта
- `session` — сессии пользователей и настройки

---

### 3. Реализованные API эндпоинты

#### 3.1. Получение дерева репозиториев (корневой уровень)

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

#### 3.2. Получение потомков по родителю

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

#### 3.3. Получение слоёв артефакта по digest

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

#### 3.4. Получение манифеста артефакта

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
- `layer_count` - количество слоёв (только реальные слои, влияющие на файловую систему: ADD, RUN, COPY)

---

#### 3.5. Аутентификация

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

#### 3.6. Получение полной информации об артефакте

**Эндпоинт**: `GET /api/v1/artifact/{repo}/{tag}`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |
| tag | string | Да | Тег образа |

**Query параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| platform | string | Нет | Платформа (например, linux/amd64, linux/arm64) |

**Пример запроса**:

```
GET /api/v1/artifact/whoami/latest?platform=linux/amd64
```

**Ответ**:

```json
{
  "repository": "whoami",
  "tag": "latest",
  "digest": "sha256:abc123def456...",
  "size": 3145728,
  "size_human": "3.0 MB",
  "architecture": "amd64",
  "os": "linux",
  "os_version": "3.19",
  "layer_count": 3,
  "config": {
    "architecture": "amd64",
    "os": "linux",
    "config": {
      "Cmd": ["/hello"],
      "Entrypoint": null,
      "Env": ["PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"]
    }
  },
  "annotations": {
    "org.opencontainers.image.source": "https://github.com/test/whoami"
  },
  "subject": "sha256:subject123...",
  "tags": ["latest", "1.0", "1.1"],
  "layer_sizes": [1024000, 2048000, 73728],
  "total_file_count": 156,
  "overwritten_bytes": 524288
}
```

**Описание полей**:

- `repository` - путь к репозиторию
- `tag` - тег образа
- `digest` - digest манифеста (sha256:...)
- `size` - общий размер в байтах
- `size_human` - размер в читаемом формате
- `architecture` - архитектура (amd64, arm64, etc.)
- `os` - операционная система
- `os_version` - версия ОС
- `layer_count` - количество слоёв (только реальные слои, влияющие на файловую систему)
- `config` - конфигурация образа (OCI config JSON)
- `annotations` - аннотации манифеста
- `subject` - ссылка на родительский образ (если есть)
- `tags` - все теги репозитория
- `layer_sizes` - массив размеров каждого слоя
- `total_file_count` - общее количество файлов (если доступно)
- `overwritten_bytes` - количество перезаписанных байт между слоями

---

#### 3.7. Получение файловой системы слоя

**Эндпоинт**: `GET /api/v1/artifact/{repo}/{tag}/fs`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |
| tag | string | Да | Тег образа |

**Query параметры**:
| Параметр | Тип | Обязательный | Значение по умолчанию | Описание |
|----------|-----|--------------|----------------------|----------|
| layer | int | Нет | последний слой | Номер слоя (1-based) |
| filter | string | Нет | - | Фильтр по имени (substring) |
| type | string | Нет | all | Тип: file, directory, all |
| page | int | Нет | 1 | Номер страницы |
| page_size | int | Нет | 50 | Количество элементов |
| mode | string | Нет | full | Режим: full (полный слепок с change_type) или diff (только изменения) |

**Пример запроса**:

```
GET /api/v1/artifact/whoami/latest/fs?layer=2&filter=nginx&type=file&page=1&page_size=50
```

**Ответ**:

```json
{
  "layer_index": 2,
  "layer_digest": "sha256:abc123...",
  "total_files": 156,
  "total_directories": 23,
  "total_size": 2048000,
  "nodes": [
    {
      "name": "bin",
      "type": "directory",
      "path": "/bin",
      "size": 4096,
      "mode": 493,
      "change_type": "added",
      "children": [
        {
          "name": "sh",
          "type": "file",
          "path": "/bin/sh",
          "size": 102400,
          "mode": 493,
          "change_type": "added"
        }
      ]
    },
    {
      "name": "etc",
      "type": "directory",
      "path": "/etc",
      "size": 4096,
      "mode": 493,
      "change_type": "modified",
      "children": [
        {
          "name": "nginx",
          "type": "directory",
          "path": "/etc/nginx",
          "size": 4096,
          "change_type": "added"
        }
      ]
    },
    {
      "name": "var",
      "type": "directory",
      "path": "/var",
      "size": 0,
      "change_type": "removed"
    }
  ]
}
```

**Описание полей**:

- `layer_index` - номер слоя (1-based)
- `layer_digest` - digest слоя
- `total_files` - общее количество файлов
- `total_directories` - общее количество директорий
- `total_size` - общий размер в байтах
- `nodes` - дерево файлов/директорий
  - `name` - имя файла/директории
  - `type` - тип: "file", "directory"
  - `path` - полный путь
  - `size` - размер файла (0 для директорий)
  - `mode` - права доступа (octal)
  - `change_type` - тип изменения относительно предыдущего слоя (только для mode=diff):
    - `added` - добавлен в этом слое
    - `modified` - изменён относительно предыдущего слоя
    - `removed` - удалён (присутствует в предыдущем слое)
    - `null` - файл не изменился (для mode=full)
  - `children` - дочерние элементы (для директорий)

---

#### 3.8. Получение содержимого файла

**Эндпоинт**: `GET /api/v1/artifact/{repo}/{tag}/file`

**Статус**: Возвращает gzip вместо распакованного контента (нужно исправить)

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |
| tag | string | Да | Тег образа |

**Query параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| path | string | Да | Путь к файлу (URL-encoded, например %2Fetc%2Fnginx.conf) |
| layer | int | Нет | Номер слоя (по умолчанию - последний, где файл существует) |

**Пример запроса**:

```
GET /api/v1/artifact/whoami/latest/file?path=%2Fetc%2Fpasswd&layer=1
```

**Ответ** (для текстовых файлов - Content-Type: text/plain):

```
root:x:0:0:root:/root:/bin/sh
daemon:x:1:1:daemon:/usr/sbin:/usr/sbin/nologin
...
```

**Ответ** (для бинарных файлов - Content-Type: application/octet-stream):

```
<binary data>
```

**Параметры ответа при ошибке**:

```json
{
  "path": "/etc/nginx/nginx.conf",
  "size": 2048,
  "content_type": "text",
  "data": "...",
  "truncated": false
}
```

- `path` - путь к файлу
- `size` - размер файла в байтах
- `content_type` - тип: "text" или "binary"
- `data` - содержимое файла (если <= 1MB)
- `truncated` - true, если файл был обрезан ( > 1MB)

---

#### 3.9. Скачивание файла

**Эндпоинт**: `GET /api/v1/artifact/{repo}/{tag}/download`

**Статус**: Возвращает gzip вместо распакованного контента (нужно исправить)

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |
| tag | string | Да | Тег образа |

**Query параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| path | string | Да | Путь к файлу (URL-encoded) |
| layer | int | Нет | Номер слоя |

**Пример запроса**:

```
GET /api/v1/artifact/whoami/latest/download?path=%2Fbin%2Fsh
```

**Ответ**: Бинарный поток файла (Content-Type: application/octet-stream)

---

#### 3.10. Использование слоёв тегами (для таблицы слои × теги)

**Эндпоинт**: `GET /api/v1/artifact/{repo}/layers-usage`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |

**Пример запроса**:

```
GET /api/v1/artifact/whoami/layers-usage
```

**Ответ**:

```json
{
  "repository": "whoami",
  "tags": ["1.0", "1.1", "1.5", "latest"],
  "layers": [
    {
      "index": 1,
      "digest": "sha256:abc123...",
      "size": 1024000,
      "used_by": ["1.0", "1.1", "1.5", "latest"]
    },
    {
      "index": 2,
      "digest": "sha256:def456...",
      "size": 2048000,
      "used_by": ["1.1", "1.5", "latest"]
    },
    {
      "index": 3,
      "digest": "sha256:ghi789...",
      "size": 73728,
      "used_by": ["latest"]
    }
  ]
}
```

**Описание полей**:

- `repository` - путь к репозиторию
- `tags` - все теги репозитория (отсортированы)
- `layers` - массив слоёв
  - `index` - порядковый номер слоя
  - `digest` - digest слоя
  - `size` - размер слоя в байтах
  - `used_by` - теги, которые используют этот слой

---

#### 3.11. Статистика слоёв (для radar chart)

**Эндпоинт**: `GET /api/v1/artifact/{repo}/{tag}/layer-stats`

**Path параметры**:
| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| repo | string | Да | Путь к репозиторию |
| tag | string | Да | Тег образа |

**Пример запроса**:

```
GET /api/v1/artifact/whoami/latest/layer-stats
```

**Ответ**:

```json
{
  "layers": [
    {
      "index": 1,
      "size": 1024000,
      "percent": 32.5,
      "command": "ADD ...",
      "file_stats": {
        "total_files": 516,
        "added_files": 516,
        "modified_files": 0,
        "removed_files": 0,
        "written_bytes": 8437140,
        "overwritten_bytes": 0,
        "deleted_bytes": 0
      },
      "fs_stats": {
        "total_files": 516,
        "added_files": 516,
        "modified_files": 0,
        "removed_files": 0,
        "written_bytes": 8437140,
        "overwritten_bytes": 0,
        "deleted_bytes": 0
      },
      "unarchived_fs_size": 8437140,
      "top_files": [
        {"rank": 1, "path": "/bin/busybox", "size": 1024000, "size_human": "1.0 MB"},
        {"rank": 2, "path": "/lib/libc.so", "size": 512000, "size_human": "512.0 KB"}
      ]
    }
  ],
  "total_size": 3145728,
  "total_size_human": "3.0 MB"
}
```

**Описание полей**:

- `layers` - массив слоёв
  - `index` - номер слоя
  - `size` - размер в байтах
  - `digest` - digest слоя (sha256:...) или "empty" для пустых слоёв
  - `percent` - процент от общего размера
  - `command` - команда Dockerfile, создавшая слой
  - `file_stats` - статистика изменений между **сырыми тар-архивами** текущего и предыдущего слоя (показывает, какие файлы физически присутствуют в таре каждого слоя):
    - `total_files` - общее количество файлов в слое
    - `added_files` - добавлено файлов (относительно предыдущего сырого тара)
    - `modified_files` - изменено файлов
    - `removed_files` - удалено файлов
    - `written_bytes` - записано байт
    - `overwritten_bytes` - перезаписано байт
    - `deleted_bytes` - удалено байт
  - `fs_stats` - статистика изменений между **кумулятивными слепками файловой системы** (учитывает все предыдущие слои, даёт реальную картину изменений):
    - те же поля, что и `file_stats`, но на основе полной ФС, а не отдельных таров
  - `unarchived_fs_size` - размер файловой системы (без сжатия) для данного слоя
  - `top_files` - топ-10 самых больших файлов в артефакте (отсортированы по убыванию размера):
    - `rank` - порядковый номер
    - `path` - полный путь к файлу
    - `size` - размер в байтах
    - `size_human` - размер в читаемом формате
- `total_size` - общий размер всех слоёв
- `total_size_human` - общий размер в читаемом формате

**Пример для traefik:v3.6.7, слой 5 (COPY entrypoint.sh)**:
- `file_stats`: added=1 (entrypoint.sh, 419B), removed=4 (/usr, /usr/local, /usr/local/bin, traefik — 176MB), modified=0
- `fs_stats`: added=1 (entrypoint.sh, 419B), removed=0, modified=0 ✓

---

### 4. Тестирование

- **Unit-тесты**: расположены в `*_test.go` файлах рядом с исходным кодом
- **Интеграционные тесты**: в директории `integration/`, требуют подключения к реальному registry
- **Запуск unit-тестов**: `go test ./... -v -short`
- **Запуск интеграционных тестов**: `go test ./integration/... -v`

#### Интеграционные тесты filesystem

Тесты в `integration/fs_test.go` проверяют:
- `TestFullModeChangeType` - full mode возвращает change_type для файлов
- `TestDiffModeShowsOnlyChanged` - diff mode показывает только changed файлы с родительскими директориями
- `TestLayerStatsDigest` - layer-stats возвращает правильные digest для реальных слоёв и "empty" для пустых
- `TestDiffModeFilterByChangeType` - фильтрация по change_type работает корректно
- `TestLayerStatsFsStats` - fs_stats показывает правильную статистику по кумулятивному слепку ФС (COPY entrypoint.sh: added=1, removed=0)
- `TestLayerStatsTopFiles` - top_files содержит топ-10 файлов, отсортированных по размеру

**Ожидаемые результаты для traefik:v3.6.7**:
- 9 слоёв (4 реальных + 5 пустых)
- Layer 4: /usr/local/bin/traefik имеет change_type="added"
- Diff mode: показывает только changed файлы
- Layer 5 (COPY entrypoint.sh): fs_stats.removed_files = 0

---

### 5. Окружение разработки

Для тестирования использовать тестовую OCI registry: Zot
Подключение:
URL: zot.dhlaptop.duckdns.org
Login: admin
Password: admin

Для кэша можно использовать Valkey (Redis fork)
Адрес: localhost:30379

---

### 6. Известные проблемы

#### 6.1. Проблема с индексацией слоёв для некоторых образов

**Описание**: При вызове `GET /api/v1/artifact/{repo}/{tag}` для некоторых образов (например, kafka:4.1.1) все слои получают одинаковый digest в базе данных, что приводит к некорректной работе filesystem endpoint для слоёв > 1.

**Симптомы**:
- `GET /api/v1/artifact/{repo}/{tag}/fs?layer=1` - работает корректно, показывает `change_type: "added"` для всех файлов
- `GET /api/v1/artifact/{repo}/{tag}/fs?layer=2` и выше - возвращает те же данные что и layer 1, change_type не показывается

**Причина**: Проблема в функции `EnsureAndIndexImage` в `artifact_service.go`. При создании `layerAdapter` для всех слоёв используется некорректный digest.

**Статус**: Требует исправления

#### 6.2. File и Download endpoints возвращают gzip

**Описание**: Endpoints `/artifact/{repo}/{tag}/file` и `/artifact/{repo}/{tag}/download` возвращают содержимое файлов в формате gzip вместо распакованного текста.

**Статус**: Требует исправления

#### 6.3. Проблема с вложенностью файлов в BuildFileTree

**Описание**: Файлы добавлялись в корень, если родитель ещё не был обработан.

**Решение**: Добавлена сортировка файлов по уровню (глубине пути) перед построением дерева в функции `BuildFileTree`.

**Статус**: Исправлено

---

### 7. Команды для диагностики registry

Используй `regctl` (или `skopeo` как альтернативу):

```bash
# Список репозиториев
regctl repo ls <registry>

# Теги репозитория
regctl tag ls <registry>/<repo>

# Инспекция образа (размер слоёв, конфиг)
regctl image inspect <registry>/<repo>:<tag>
```

**Тестовые registry**:
| Registry | URL | Auth |
|----------|-----|------|
| Тестовый | zot.dhlaptop.duckdns.org | admin:admin |
| Основной | zot.denhax.ru | admin:admin |
