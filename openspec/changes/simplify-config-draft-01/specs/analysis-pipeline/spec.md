## ADDED Requirements

### Requirement: Independent source checks

Линтинг SHALL разделять выбор правил, layout-покрытие, декларации и imports, передавая общий набор выбранных файлов и диагностик. Проверки SHALL NOT зависеть от наличия нарушения другой. Signatures, SSA и определение call targets SHALL NOT входить в pipeline.

#### Scenario: Independent restrictions
- **WHEN** выбранный файл имеет запрещённую декларацию и запрещённый импорт
- **THEN** успешный разбор позволяет сообщить оба нарушения

### Requirement: Parse-once source snapshot

Каждый выбранный исходник SHALL читаться и разбираться не более одного раза за lint. Pipeline SHALL NOT загружать Go-пакеты, проверять типы, компилировать проект или скачивать зависимости. Отсутствие выбранных Go-файлов SHALL давать пустой успешный отчёт. Ошибка чтения либо синтаксиса выбранного исходника SHALL останавливать анализ как операционная ошибка.

#### Scenario: Empty selection
- **WHEN** for не выбирает ни одного существующего исходника
- **THEN** lint возвращает пустой отчёт без no-packages или missing-file ошибки

#### Scenario: Type error is not syntax error
- **WHEN** синтаксически корректный выбранный файл обращается к неопределённому идентификатору
- **THEN** отсутствие type checking не мешает архитектурным проверкам

#### Scenario: Selected syntax error
- **WHEN** выбранный не исключённый файл синтаксически повреждён
- **THEN** CLI получает операционную ошибку, а не обычный отчёт нарушений

### Requirement: Selection-first diagnostic pipeline

Выбор правил SHALL предшествовать разбору исключённых исходников. Нарушения покрытия, layout, деклараций, imports и overlap warnings SHALL собираться в общем отчёте. Архитектурная ошибка SHALL NOT прекращать независимые проверки. Финальные счётчики и сортировка SHALL сохранять контракт CLI.

#### Scenario: Excluded broken source
- **WHEN** синтаксически повреждённый файл исключён из всех применимых правил
- **THEN** он не разбирается и не останавливает lint

#### Scenario: Rule provenance
- **WHEN** файл не проходит несколько применимых политик
- **THEN** диагностика позволяет определить адрес каждой нарушенной политики

### Requirement: Build-independent source inventory

Все проверки SHALL использовать один набор выбранных filesystem-исходников независимо от GOOS, GOARCH и build tags. Скрытые и тестовые файлы SHALL оставаться исключёнными. Линтер SHALL NOT обещать проверку корректности сборки; её SHALL выполнять отдельные Go-инструменты.

#### Scenario: Mutually exclusive platform sources
- **WHEN** в выбранном дереве есть linux- и windows-исходники
- **THEN** оба проверяются независимо без требования собрать их вместе

#### Scenario: Unselected invalid source
- **WHEN** за пределами всех for находится синтаксически неверный Go-файл
- **THEN** он не останавливает проверку выбранной области

## REMOVED Requirements

### Requirement: Concrete independently configured services
**Reason**: Старый набор сервисов, включая signatures и call analysis, заменён независимыми source-проверками.
**Migration**: Использовать новый pipeline без обещаний удалённых механизмов.

### Requirement: Shared project loading
**Reason**: Go package/type loading и no-packages failure удалены.
**Migration**: Выбранные файлы разбираются напрямую один раз; пустой выбор допустим.

### Requirement: Ordered lint execution and shared report
**Reason**: Порядок с обязательной загрузкой пакетов и signature-сервисом больше не существует.
**Migration**: Использовать selection-first pipeline с общим отчётом.

### Requirement: Filesystem and compiled-source boundaries
**Reason**: Разделение filesystem и текущей compiled build заменено единым filesystem-набором.
**Migration**: Все выбранные platform/tagged files проверяются без компиляции.
