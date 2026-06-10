# UML Documentation Guidelines

This document contains rules for writing UML diagrams in this project, including PlantUML.

---

## General Rules

1. All text in Russian or all in English — do not mix without reason
2. Business stage names in Russian
3. SQL entities, tables, procedures names — as in data model (Latin)
4. Keep labels brief, formal, and neutral
5. Diagrams must be compilable in PlantUML without syntax errors
6. Use consistent terminology across all diagrams

---

## Sequence Diagram Rules

### Required elements

```plantuml
autonumber
hide footbox
```

### Participants

```plantuml
actor "Инженер" as eng
participant "Система" as sys
database "База данных" as db
```

- Use `actor` for people and external roles
- Use `participant` for application system
- Use `database` for database

### Message format

```plantuml
actor -> sys : MethodName(param1, param2)
sys -> db : SELECT / INSERT / UPDATE / CALL ...
activate db
db --> sys : result
deactivate db
sys --> actor : output
```

### Activate/deactivate rules

- `activate db` only after `sys -> db`
- `deactivate db` after `db --> sys`
- For `sys` activation: after incoming call, release after final response to user

### Internal logic

```plantuml
sys -> sys : Проверка входных данных
```

### Triggers

Show as DB action after INSERT/UPDATE, not as separate participant:

```plantuml
sys -> db : INSERT INTO installations
activate db
db --> sys : installation_id
deactivate db
sys -> db : TRIGGER trigger_set_installation_date
activate db
db --> sys : installation_date recorded
deactivate db
```

### Notes

Use only for input/output data of stage, not for duplicated information:

```plantuml
note right of eng
Выходные данные:
- demand_id
end note
```

### Separation

Use `== Stage Name ==` for logical blocks.

---

## Triggers/Procedures Diagram Rules

### Package structure

```plantuml
package "База данных" {
  package "Триггеры" { ... }
  package "Хранимые процедуры" { ... }
}
package "Таблицы" { ... }
```

### Elements

- Tables: `database`
- Triggers/Procedures: `rectangle` with text in label, not nested syntax

### Label format for triggers/procedures

```plantuml
rectangle "trigger_name\n—\nСобытие: INSERT\nТаблица: unloads" as t1
```

### DO NOT use

```plantuml
rectangle "trigger_x" as t1 {
  :Событие ...
  note: ...
}
```

### Connections

Brief labels:

```plantuml
t1 --> fuels_table : запись installation_date
p1 --> demand_table : чтение quantity
```

---

## What NOT to Do

### Wrong: activate without prior call

```plantuml
activate db
db --> sys : result
```

without previous `sys -> db`.

### Wrong: misleading data source

```plantuml
sys -> sys : CalculateTotal()
db --> sys : total
```

(misleading source of `total`)

### Wrong: verbose informal labels

Avoid verbose informal labels like:

- "система чёт там проверяет"
- "отправляет инфу"
- "всё ок"

---

## Diagrams Location

All PlantUML source files are in `/docs/`:

- `use-cases.puml` — use case diagram
- `sequence.puml` — sequence/interaction diagram
- `triggers-procedures.puml` — DB triggers and procedures overview
- `er-diagram.puml` — entity-relationship diagram
- `fuel-lifecycle.puml` — fuel status lifecycle state diagram

---

## Diagram Types

### Use Case Diagram

Shows actors and their interactions with system features.

### Sequence Diagram

Shows chronological sequence of interactions between components.

### ER Diagram

Shows entity relationships in the database.

### State Diagram

Shows lifecycle and state transitions (e.g., fuel status lifecycle).

### Triggers/Procedures Overview

Shows database triggers, stored procedures, and their relationships to tables.
