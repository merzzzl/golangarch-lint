## MODIFIED Requirements

### Requirement: Package-directory name consistency

Для выбранного исходника имя пакета SHALL совпадать с именем непосредственного каталога. Пакеты main и пакет в корне проекта SHALL освобождаться от проверки. Несовпадение SHALL давать package-dir-binding. Проверка SHALL использовать AST без загрузки или компиляции Go-пакетов.

#### Scenario: Mismatched package
- **WHEN** выбранный файл в internal/storage объявляет package data
- **THEN** возникает package-dir-binding

#### Scenario: Entry point package
- **WHEN** выбранный файл объявляет main либо расположен в корне проекта
- **THEN** имя пакета не отклоняется этой проверкой

## ADDED Requirements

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

## REMOVED Requirements

### Requirement: Independent directory shape permissions
**Reason**: Отдельные flat/subdirs заменены допустимыми layout-путями.
**Migration**: Описать допустимые расположения Go-файлов через for.

### Requirement: Allowed and required filename sets
**Reason**: Filenames удалён, а glob больше не требует наличия файла.
**Migration**: Перенести разрешённые пути в layout for без требования существования.

### Requirement: Filesystem filename coverage
**Reason**: Отдельная filename-проверка заменена полным покрытием layout.
**Migration**: Использовать layout-unmatched для неожиданных исходников.

### Requirement: Disabled and single-declaration binding
**Reason**: Binding modes и лимит деклараций удалены.
**Migration**: Разрешать конкретные декларации списками layout; ограничения количества не переносить.

### Requirement: Name binding
**Reason**: Специальный режим заменён filename-prefix подстановками в списках имён.
**Migration**: Использовать `${public_prefix}` и `${private_prefix}` явно.

### Requirement: Receiver ownership binding
**Reason**: Отдельный receiver-режим заменён квалифицированными glob-именами методов.
**Migration**: Использовать Receiver.Method или `${public_prefix}.*`; существование типа проверяет компилятор, не линтер.

### Requirement: Other declarations in receiver layout
**Reason**: Определение владельца переменных по типам пакета удалено.
**Migration**: Описывать разрешённые имена vars/consts напрямую.

### Requirement: Whole-file alternative binding modes
**Reason**: Нет альтернативных binding modes или выбора варианта с меньшим числом ошибок.
**Migration**: Все применимые layout-политики проверяются независимо.

### Requirement: Consolidation warnings
**Reason**: Советы объединить файлы исключены из архитектурного ядра.
**Migration**: Layout-scattered больше не выдаётся; автоматической замены нет.
