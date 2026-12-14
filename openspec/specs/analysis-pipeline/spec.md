# analysis-pipeline specification

## Purpose

Описать независимые source-проверки с общим snapshot и отдельный opt-in typed AST-анализ, их порядок, границы загрузки и общий детерминированный отчёт.

## Requirements

### Requirement: Independent source checks

Линтинг SHALL разделять выбор правил, layout-покрытие, декларации и imports, передавая общий source snapshot и отчёт. Проверки SHALL NOT зависеть от наличия нарушения другой. При включённом ast SHALL запускаться дополнительный независимый анализ зависимостей слоёв; imports SHALL оставаться source-only. Signatures SHALL NOT возвращаться.

#### Scenario: Independent restrictions
- **WHEN** выбранный файл имеет запрещённую декларацию и запрещённый импорт
- **THEN** успешный разбор позволяет сообщить оба нарушения

#### Scenario: Both policies active
- **WHEN** файл нарушает imports и ast.depends
- **THEN** архитектурная ошибка одной проверки не подавляет другую

### Requirement: Parse-once source snapshot

Без ast каждый выбранный исходник SHALL читаться и разбираться не более одного раза за lint; package/type loading, compilation и dependency download SHALL NOT выполняться. Отсутствие выбранных Go-файлов SHALL давать пустой успешный отчёт. Ошибка чтения либо синтаксиса выбранного исходника SHALL останавливать анализ как операционная ошибка. Включённый ast SHALL иметь отдельный typed snapshot текущей сборки.

#### Scenario: Empty selection
- **WHEN** for не выбирает ни одного существующего пакета и ast отсутствует
- **THEN** lint возвращает пустой успешный отчёт

#### Scenario: Type error is not syntax error
- **WHEN** ast отсутствует и синтаксически корректный выбранный файл обращается к неопределённому идентификатору
- **THEN** отсутствие type checking не мешает source-проверкам

#### Scenario: Selected syntax error
- **WHEN** выбранный не исключённый файл синтаксически повреждён
- **THEN** CLI получает операционную ошибку, а не обычный отчёт нарушений

### Requirement: Selection-first diagnostic pipeline

Выбор правил SHALL предшествовать разбору исключённых source-исходников. Source- и AST-нарушения SHALL собираться в общем отчёте. Архитектурная ошибка SHALL NOT прекращать независимые проверки. Финальные счётчики и сортировка SHALL сохранять контракт CLI. Исключения rules/layout SHALL NOT скрывать ошибки загрузки пакетов, необходимых включённому ast.

#### Scenario: Excluded broken source
- **WHEN** ast отсутствует и синтаксически повреждённый файл исключён из всех применимых rules
- **THEN** он не разбирается и не останавливает lint

#### Scenario: Rule provenance
- **WHEN** файл не проходит несколько применимых политик
- **THEN** диагностика позволяет определить адрес каждой нарушенной политики

#### Scenario: Excluded source required by AST
- **WHEN** rules.exclude исключает файл, но включённый AST-loader требует его пакет и находит ошибку типов
- **THEN** lint завершается операционной ошибкой загрузки

### Requirement: Build-independent source inventory

Source-проверки SHALL использовать выбранные filesystem-исходники независимо от GOOS, GOARCH и build tags. Скрытые и тестовые файлы SHALL оставаться исключёнными. AST-проверки SHALL относиться только к текущей Go-сборке; линтер SHALL NOT обещать анализ всех сборок или замену отдельной проверки корректности проекта Go-инструментами.

#### Scenario: Mutually exclusive platform sources
- **WHEN** в выбранных пакетах есть linux- и windows-исходники
- **THEN** оба проверяются source-политиками независимо без требования собрать их вместе

#### Scenario: Unselected invalid source
- **WHEN** ast отсутствует и вне выбранных пакетов находится синтаксически неверный Go-файл
- **THEN** он не останавливает source-проверку

#### Scenario: Inactive platform implementation
- **WHEN** windows-реализация исключена активной linux-сборкой
- **THEN** она не становится concrete target текущего AST-анализа

### Requirement: AST opt-in activation

Отсутствующий или пустой ast SHALL не запускать загрузку типов, SSA или анализ вызовов. Непустой ast SHALL включать дополнительный этап обычного lint без отдельного флага. Docs SHALL только описывать политики, не загружая пакеты и не анализируя вызовы.

#### Scenario: Empty AST block
- **WHEN** ast равен [] и source-синтаксис корректен, но зависимости недоступны
- **THEN** source-проверки выполняются без попытки загрузки этих зависимостей

#### Scenario: AST only
- **WHEN** rules пуст, но ast описывает слой с исходниками
- **THEN** lint выполняет анализ этого слоя независимо от source selection

#### Scenario: Documentation with AST
- **WHEN** ast задан, но исходники не компилируются
- **THEN** docs может успешно генерировать инструкции из корректного конфига

### Requirement: Typed analysis boundaries

Включённый AST-этап SHALL использовать Go toolchain, доступные зависимости, активные GOOS/GOARCH/build tags и не включать test variants. Он SHALL проверять все функции выбранных слоёв, а не только достижимые из main. Ошибки загрузки/типов нужных пакетов SHALL возвращаться как операционные ошибки, а не трактоваться как отсутствие запрещённых целей.

#### Scenario: Library root
- **WHEN** проект не имеет main, но библиотечный слой содержит запрещённый вызов
- **THEN** AST-проверка обнаруживает нарушение

#### Scenario: Missing dependency
- **WHEN** включённый AST-этап не может загрузить необходимую зависимость
- **THEN** lint возвращает операционную ошибку с причиной

#### Scenario: No AST matches
- **WHEN** ни один ast.for не выбрал пакет
- **THEN** этап успешно завершается без ошибки no packages и без ненужной загрузки
