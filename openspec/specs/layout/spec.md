# layout specification

## Purpose

Зафиксировать закрытый layout выбранных Go-исходников, относительную композицию каталогов/файлов, необязательность совпадений и согласованность имени пакета с каталогом.

## Requirements

### Requirement: Package-directory name consistency

Для выбранного исходника имя пакета SHALL совпадать с именем непосредственного каталога. Пакеты main и пакет в корне проекта SHALL освобождаться от проверки. Несовпадение SHALL давать package-dir-binding. Проверка SHALL использовать AST без загрузки или компиляции Go-пакетов.

#### Scenario: Mismatched package
- **WHEN** выбранный файл в internal/storage объявляет package data
- **THEN** возникает package-dir-binding

#### Scenario: Entry point package
- **WHEN** выбранный файл объявляет main либо расположен в корне проекта
- **THEN** имя пакета не отклоняется этой проверкой

### Requirement: Closed source layout

Каждый не исключённый Go-файл внутри области с layout SHALL достигать разрешающего файлового листа. При отсутствии такого пути SHALL возникать layout-unmatched уровня error. Структура SHALL ограничивать Go-исходники, а не произвольные non-Go-файлы или пустые каталоги.

#### Scenario: Unexpected file
- **WHEN** layout разрешает package.go и run.go, но в выбранном каталоге есть other.go
- **THEN** other.go получает layout-unmatched

#### Scenario: Unexpected descendant source
- **WHEN** layout разрешает только прямой run.go, а исходник находится в nested/run.go
- **THEN** вложенный исходник получает layout-unmatched

#### Scenario: Empty or non-Go directory
- **WHEN** дополнительный каталог не содержит проверяемых Go-файлов
- **THEN** само его существование не нарушает layout

### Requirement: Optional path occurrences

For SHALL разрешать совпадающие существующие пути без требования хотя бы одного совпадения. Отсутствие package.go, run.go или целого каталога SHALL NOT создавать missing-file диагностику. Layout SHALL NOT подразумевать ограничение количества деклараций на файл.

#### Scenario: One allowed file is absent
- **WHEN** layout разрешает package.go и run.go, но существует только run.go
- **THEN** отсутствие package.go не является нарушением

### Requirement: Nested structural composition

Layout-ветка SHALL сопоставлять каталоги и применять дочерний layout относительно каждого совпадения. Файловый лист SHALL сопоставлять файлы. Разрешения деклараций SHALL находиться только в листьях; соседние листья и родители SHALL NOT передавать друг другу разрешения.

#### Scenario: Reused service layout
- **WHEN** каталог internal/services применяет ветку for `["*"]` с шаблоном service
- **THEN** каждый выбранный сервис получает собственную базу путей
- **AND** прямой Go-файл в internal/services остаётся неразрешённым без файлового листа

#### Scenario: No inherited variables
- **WHEN** лист package.go разрешает Err*, а соседний run.go не содержит vars
- **THEN** vars в run.go запрещены

#### Scenario: Direct multi-segment leaf
- **WHEN** лист содержит for `["handlers/*.go"]`
- **THEN** совпадающие файлы разрешаются без обязательной отдельной ветки handlers
