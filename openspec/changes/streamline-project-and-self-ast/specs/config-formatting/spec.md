## REMOVED Requirements

### Requirement: AI editing guidance header

**Reason**: Пользователь отменил генерацию служебного AI-заголовка в архитектурном YAML.
**Migration**: Удалять только полностью распознанный собственный начальный блок; больше не генерировать его. Пользовательские комментарии и отдельный generated Markdown сохраняются.

## ADDED Requirements

### Requirement: Banner-free canonical formatting

Format SHALL NOT добавлять в YAML инструкции агентам или команду регенерации Markdown. Полностью распознанный собственный начальный guidance-блок SHALL удаляться; остальная конфигурация SHALL форматироваться с сохранением presentation graph, комментариев и эффективных разрешений.

#### Scenario: Formatting without a managed header
- **WHEN** валидный документ не содержит собственного guidance-блока
- **THEN** format канонизирует YAML и не создаёт такой блок

#### Scenario: Removing the recognized managed block
- **WHEN** документ начинается с полного распознаваемого guidance-блока formatter
- **THEN** удаляется только этот блок, а пользовательские комментарии после него и YAML-содержимое сохраняются

#### Scenario: Unrecognized comment content
- **WHEN** начало документа содержит пользовательские комментарии или неполный/чужой блок
- **THEN** format не удаляет их как служебный header

#### Scenario: Repeated formatting
- **WHEN** format повторяется на каноническом документе без баннера
- **THEN** байты не меняются и баннер не возвращается

### Requirement: Format remains an independent action

Format SHALL работать без go.mod, загрузки типов и генерации документации. Только выбранный YAML SHALL изменяться атомарно с сохранением permission bits и YAML semantics; symlink-файл SHALL отклоняться. Совмещение действий SHALL сохранять порядок format → docs → lint.

#### Scenario: Format-only non-module project
- **WHEN** выбран только format и YAML валиден, но рядом нет go.mod или Go-исходников
- **THEN** форматирование успешно и Markdown не создаётся

#### Scenario: Invalid document
- **WHEN** конфигурация невалидна
- **THEN** format сообщает operational error и оставляет исходные байты неизменными

#### Scenario: Combined actions
- **WHEN** выбраны format, docs и lint в любом порядке аргументов
- **THEN** каждое действие выполняется один раз в порядке format → docs → lint
