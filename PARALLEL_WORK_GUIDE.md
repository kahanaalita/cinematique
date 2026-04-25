# Параллельная разработка с синхронизацией контекста

## Обзор

Этот гид описывает, как организовать параллельную разработку с несколькими агентами (вкладками), используя один общий файл-план (`context-sync.json`) и хуки для автоматического обновления.

---

## 1. Структура проекта

```
project/
├── context-sync.json          # Общий файл контекста (план)
├── .kiro/
│   └── hooks/
│       ├── context-sync.json  # Синхронизация при старте
│       ├── file-edit-sync.json
│       ├── file-open-sync.json
│       └── task-update.json   # Автоматическое обновление
└── services/
    ├── actor-service/
    │   └── cmd/
    │       └── server/
    │           └── main.go    # Task 1
    └── analytics-service/
        └── internal/
            └── analytics/
                └── service/
                    └── analytics_service.go  # Task 2
```

---

## 2. context-sync.json

**Файл:** `context-sync.json` (в корне проекта)

```json
{
  "tasks": {
    "task-1": {
      "status": "pending",
      "file": "services/actor-service/cmd/server/main.go",
      "progress": "Ожидание"
    },
    "task-2": {
      "status": "pending",
      "file": "services/analytics-service/internal/analytics/service/analytics_service.go",
      "progress": "Ожидание"
    },
    "task-3": {
      "status": "pending",
      "file": "k8s/deployments.yaml",
      "progress": "Ожидание"
    }
  },
  "last_updated": "2026-03-05T10:00:00Z"
}
```

**Поля:**
- `tasks` — объект с задачами
- `task-X` — идентификатор задачи
- `status` — статус (`pending`, `in_progress`, `completed`)
- `file` — путь к файлу, который реализует задачу
- `progress` — описание текущего прогресса
- `last_updated` — время последнего обновления

---

## 3. Hooks

### 3.1. context-sync.json (hook)

**Файл:** `.kiro/hooks/context-sync.json`

```json
{
  "name": "context-sync",
  "version": "1.0.0",
  "description": "Синхронизация контекста между агентами при начале задания",
  "when": {
    "type": "preTaskExecution"
  },
  "then": {
    "type": "askAgent",
    "prompt": "Прочитай текущий контекст проекта: открытые файлы, активные вкладки, недавние изменения. Используй #File или #Folder для добавления файлов в контекст. Верни краткое резюме контекста."
  }
}
```

### 3.2. file-edit-sync.json

**Файл:** `.kiro/hooks/file-edit-sync.json`

```json
{
  "name": "file-edit-sync",
  "version": "1.0.0",
  "description": "Обновление контекста при редактировании файлов",
  "when": {
    "type": "fileEdited",
    "patterns": ["**/*.go", "**/*.ts", "**/*.js", "**/*.py", "**/*.md"]
  },
  "then": {
    "type": "askAgent",
    "prompt": "Файл изменён: {{filePath}}. Обнови контекст проекта, добавив этот файл в контекст, если он важен для текущей задачи."
  }
}
```

### 3.3. file-open-sync.json

**Файл:** `.kiro/hooks/file-open-sync.json`

```json
{
  "name": "file-open-sync",
  "version": "1.0.0",
  "description": "Обновление контекста при открытии файла",
  "when": {
    "type": "fileCreated",
    "patterns": ["**/*.go", "**/*.ts", "**/*.js", "**/*.py", "**/*.md"]
  },
  "then": {
    "type": "askAgent",
    "prompt": "Файл создан: {{filePath}}. Добавь его в контекст проекта."
  }
}
```

### 3.4. task-update.json

**Файл:** `.kiro/hooks/task-update.json`

```json
{
  "name": "task-update",
  "version": "1.0.0",
  "description": "Автоматическое обновление контекста при изменении файлов задач",
  "when": {
    "type": "fileEdited",
    "patterns": [
      "services/actor-service/cmd/server/main.go",
      "services/analytics-service/internal/analytics/service/analytics_service.go",
      "k8s/deployments.yaml"
    ]
  },
  "then": {
    "type": "askAgent",
    "prompt": "Файл изменён: {{filePath}}. Обнови context-sync.json с текущим прогрессом работы."
  }
}
```

---

## 4. Рабочий процесс

### Шаг 1: Открытие трёх вкладок

**Вкладка 1 (Task 1):**
```
#[[file:context-sync.json]]
#[[file:services/actor-service/cmd/server/main.go]]
```

**Вкладка 2 (Task 2):**
```
#[[file:context-sync.json]]
#[[file:services/analytics-service/internal/analytics/service/analytics_service.go]]
```

**Вкладка 3 (Task 3):**
```
#[[file:context-sync.json]]
#[[file:k8s/deployments.yaml]]
```

### Шаг 2: Работа агентов

**Агент 1 (Task 1):**
> "Начинаю task-1. Обновляю context-sync.json."

**Агент 2 (Task 2):**
> "#[[file:context-sync.json]] Вижу, что task-1 в работе. Проверяю зависимости."

**Агент 3 (Task 3):**
> "#[[file:context-sync.json]] Вижу прогресс по всем задачам. Продолжаю task-3."

---

## 5. Автоматическое обновление через hooks

### Как это работает

1. **Агент 1** редактирует `services/actor-service/cmd/server/main.go`
2. **Hook `task-update`** срабатывает на `fileEdited`
3. **Hook вызывает `askAgent`** с инструкцией обновить `context-sync.json`
4. **Агент обновляет `context-sync.json`** с текущим прогрессом
5. **Агент 2 и 3** видят обновлённый `context-sync.json` при следующем чтении

### Пример обновления

**До:**
```json
{
  "tasks": {
    "task-1": {
      "status": "pending",
      "file": "services/actor-service/cmd/server/main.go",
      "progress": "Ожидание"
    }
  },
  "last_updated": "2026-03-05T10:00:00Z"
}
```

**После:**
```json
{
  "tasks": {
    "task-1": {
      "status": "in_progress",
      "file": "services/actor-service/cmd/server/main.go",
      "progress": "Реализованы endpoints /actors, /actors/{id}"
    }
  },
  "last_updated": "2026-03-05T10:15:00Z"
}
```

---

## 6. Преимущества

| Преимущество | Описание |
|--------------|----------|
| **Прозрачность** | Все агенты видят прогресс других |
| **Гибкость** | Можно работать параллельно в разных вкладках |
| **Простота** | Нет внешних зависимостей, только файлы |
| **История** | `last_updated` показывает актуальность |

---

## 7. Ручное обновление (альтернатива hooks)

Если hooks не срабатывают, агенты могут обновлять `context-sync.json` вручную:

```
#[[file:context-sync.json]]
Обновил task-2, статус: in_progress
```

---

## 8. Troubleshooting

### Проблема: Hook не срабатывает

**Решение:** Проверьте путь к файлу в `patterns`. Убедитесь, что путь относительный и совпадает с реальным.

### Проблема: Агент не видит обновления

**Решение:** Агент должен явно прочитать `context-sync.json` через `#[[file:context-sync.json]]` или `readFile`.

### Проблема: Конфликты при одновременном редактировании

**Решение:** Используйте `last_updated` для определения актуальности. Последнее обновление перезаписывает предыдущее.

---

## 9. Итоговая структура

```
project/
├── context-sync.json          # Общий файл контекста
├── .kiro/
│   └── hooks/
│       ├── context-sync.json  # Синхронизация при старте
│       ├── file-edit-sync.json
│       ├── file-open-sync.json
│       └── task-update.json   # Автоматическое обновление
└── services/
    ├── actor-service/
    │   └── cmd/
    │       └── server/
    │           └── main.go    # Task 1
    └── analytics-service/
        └── internal/
            └── analytics/
                └── service/
                    └── analytics_service.go  # Task 2
```

---

## 10. Чеклист

- [ ] Создан `context-sync.json` в корне проекта
- [ ] Созданы hooks в `.kiro/hooks/`
- [ ] Указаны правильные пути к файлам задач в `task-update.json`
- [ ] Каждый агент открывает `context-sync.json` в своей вкладке
- [ ] Агенты обновляют `context-sync.json` при выполнении задач

---

**Готово!** Теперь вы можете работать параллельно с несколькими агентами, синхронизируя контекст через один файл-план.
