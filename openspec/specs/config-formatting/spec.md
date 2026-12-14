# config-formatting specification

## Purpose

Обеспечить единый воспроизводимый стиль архитектурного YAML без изменения разрешений, с сохранением переиспользуемых правил и понятной инструкцией для работающих с проектом ИИ-агентов.

## Requirements

### Requirement: Canonical YAML presentation

Formatter SHALL использовать отступ 2 пробела без табуляций и одинарные кавычки для всех строковых значений, но не принуждать обычные ключи к кавычкам. Непустые списки значений SHALL использовать flow-форму [], кроме imports с блочной формой. Структурные списки правил, слоёв и layout-узлов SHALL оставаться блочными. Порядок полей и элементов SHALL сохраняться.

#### Scenario: Scalar lists and imports
- **WHEN** for, funcs и imports заданы произвольным валидным YAML-стилем
- **THEN** for и funcs выводятся как списки одинарно-quoted строк в [], а imports как строки с дефисами на отдельных строках

#### Scenario: Structural lists
- **WHEN** rules, ast или layout содержит mappings
- **THEN** каждый mapping остаётся элементом блочной sequence, а не flow-объектом

#### Scenario: String scalar values
- **WHEN** значение содержит апостроф, $, glob-класс, #, Unicode либо перенос строки
- **THEN** оно получает корректную single-quoted YAML-запись с сохранением исходного строкового значения

### Requirement: Field and empty value preservation

Formatter SHALL NOT удалять или добавлять конфигурационные ключи. Отсутствие поля, null и пустая sequence SHALL сохраняться как различные представления. Все пустые sequences, включая imports и layout, SHALL сохраняться как [], либо существующая alias-ссылка на пустую sequence. Переопределения YAML merge SHALL NOT исчезать при форматировании.

#### Scenario: Empty import and declaration lists
- **WHEN** imports, depends, exclude, список деклараций, rules или ast содержит пустую sequence
- **THEN** соответствующий ключ и пустая sequence сохраняются

#### Scenario: Explicit empty layout
- **WHEN** root-правило или layout-ветка имеет layout с пустой sequence
- **THEN** после format остаётся layout: [], а не отключение ограничения

#### Scenario: Missing and null layout
- **WHEN** layout отсутствует или имеет null-значение
- **THEN** formatter не создаёт layout: [] и не вводит запрет файлов

#### Scenario: Blank imports
- **WHEN** imports отсутствует, пуст, null или []
- **THEN** formatter сохраняет отсутствие либо существующий ключ с его null/empty-sequence значением

#### Scenario: Explicit empty merge override
- **WHEN** шаблон разрешает vars [Err*], а использующее его правило переопределяет vars через []
- **THEN** vars: [] сохраняется и не раскрывает разрешение из шаблона

### Requirement: YAML graph and comment preservation

Formatter SHALL сохранять anchors, aliases, merge-семантику и пользовательские комментарии без flattening правил или подстановки ${root}. Alias-ссылки SHALL оставаться alias-ссылками, а не принудительно раскрываться ради стиля массивов. Это SHALL распространяться и на anchors пустых sequences; порядок и существование полей SHALL сохраняться.

#### Scenario: Shared layout
- **WHEN** несколько правил используют один layout anchor и YAML merge
- **THEN** после format переиспользование, merge precedence и разрешения не меняются

#### Scenario: Shared permissions list
- **WHEN** список объявлен anchor и используется alias в imports
- **THEN** alias сохраняется без превращения его в inline-массив после imports

#### Scenario: Placeholder preservation
- **WHEN** исходный imports содержит ${root}
- **THEN** в YAML остаётся строка с ${root}, а не раскрытый module path

#### Scenario: Empty anchor used by layout
- **WHEN** пустой список является anchor для явного layout
- **THEN** определение anchor и ссылка сохраняются вместе с явным запретом layout

### Requirement: AI editing guidance header

В начале YAML SHALL находиться один boilerplate-комментарий: ИИ не редактирует файл без явного запроса пользователя, читает и использует GOLANGARCH.md, а документ генерируется через golangarch-lint --docs. Команда SHALL выбирать тот же конфиг при запуске из корня проекта, включая нестандартный --config. Повторный format SHALL не дублировать заголовок.

#### Scenario: First formatting
- **WHEN** formatter обрабатывает файл без собственного boilerplate
- **THEN** заголовок добавляется перед содержимым без удаления других комментариев

#### Scenario: Repeated formatting
- **WHEN** format запускается второй раз
- **THEN** файл байтово совпадает с результатом первого запуска

#### Scenario: Custom config path
- **WHEN** форматируется явно выбранный файл с нестандартным именем
- **THEN** команда в заголовке содержит необходимый --config с корректным quoting пути

### Requirement: Validated formatting without analysis

Format SHALL валидировать единственный YAML-документ текущей схемы до записи, но SHALL NOT сканировать исходники, загружать Go-пакеты, запускать lint или требовать go.mod. Невалидный YAML, schema errors и циклические aliases SHALL оставлять исходный файл неизменным. Форматирование SHALL сохранять effective policy.

#### Scenario: Non-compiling or non-module directory
- **WHEN** конфиг валиден, но go.mod отсутствует или исходники не компилируются
- **THEN** самостоятельный --format успешно форматирует только конфиг

#### Scenario: Invalid required list
- **WHEN** исходный for пуст или конфиг содержит запрещённый imports mapping
- **THEN** formatter возвращает ошибку, а не удаляет обязательный ключ или исправляет схему молча

### Requirement: Safe file replacement

Format SHALL менять только выбранный конфиг, сохранять его permission bits и заменять файл атомарно после успешной проверки результата. При ошибке исходные байты SHALL сохраняться. Symlink-файл SHALL отклоняться без изменения ссылки или её цели. Отдельный --format SHALL NOT перегенерировать GOLANGARCH.md.

#### Scenario: Failed replacement
- **WHEN** проверка результата или запись временного файла не удалась
- **THEN** исходный конфиг остаётся целым и команда сообщает операционную ошибку

#### Scenario: Explicit action boundaries
- **WHEN** задан только --format
- **THEN** исходники и GOLANGARCH.md не изменяются
