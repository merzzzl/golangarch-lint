## ADDED Requirements

### Requirement: Unified declaration categories

Файловый layout SHALL раздельно разрешать types, vars, consts, funcs без групп видимости. Types SHALL включать все type-декларации, включая struct, interface, aliases и иные named types. Funcs SHALL включать функции и методы. Каждое top-level имя SHALL проверяться отдельно; поля, interface methods и локальные объявления SHALL не считаться top-level декларациями.

#### Scenario: Unified types
- **WHEN** types разрешает `["*"]`, а файл содержит struct, interface, named scalar и alias
- **THEN** все четыре type-декларации допускаются

#### Scenario: Independent constants
- **WHEN** consts разрешён, а vars отсутствует
- **THEN** разрешённая константа проходит, а переменная пакета отклоняется

#### Scenario: No visibility groups
- **WHEN** funcs содержит Run и runHelper
- **THEN** оба имени проверяются одним списком независимо от Go-видимости

#### Scenario: Grouped declarations and nested names
- **WHEN** файл содержит grouped vars с двумя именами, поле структуры и локальную переменную
- **THEN** оба top-level имени проверяются отдельно, поле и локальная переменная — нет

### Requirement: Deny-by-default declaration lists

Каждый вид деклараций SHALL разрешать только совпадения со своим списком glob. Отсутствие списка, null и [] SHALL запрещать все декларации этого вида; `["*"]` SHALL разрешать все. Нарушения SHALL иметь error и check type-decl-denied, var-decl-denied, const-decl-denied или func-decl-denied с позицией имени и адресом применимого правила.

#### Scenario: Missing and empty list equivalence
- **WHEN** в одном листе vars отсутствует, а в другом равен []
- **THEN** оба запрещают переменные пакета

#### Scenario: No union across policies
- **WHEN** две применимые политики разрешают разные funcs
- **THEN** функция обязана пройти обе, а разрешения не объединяются

### Requirement: Independent policy enforcement

Разрешённое имя SHALL NOT освобождать файл от другой применимой declaration-политики, layout-покрытия, import-политики или проверки имени пакета. Удалённые signatures и call-проверки SHALL NOT выполняться как неявные дополнительные ограничения.

#### Scenario: Allowed name and denied import
- **WHEN** funcs разрешает Run, но файл импортирует запрещённый пакет
- **THEN** Run проходит name-проверку, а import-denied остаётся ошибкой

### Requirement: Qualified method names

Обычная функция SHALL сопоставляться как Name, метод — как Receiver.Name. Имя receiver SHALL исключать указатель, скобки и generic arguments. Glob SHALL применяться ко всей строке; точка SHALL не быть разделителем пути и не менять обычное поведение `*`.

#### Scenario: Receiver normalization
- **WHEN** объявлен метод Run с receiver Service, *Service или *Service[T]
- **THEN** сопоставляемое имя равно Service.Run

#### Scenario: Only one receiver allowed
- **WHEN** funcs содержит `["Service.*"]`
- **THEN** Service.Run разрешён, Repository.Run и обычная Run запрещены

#### Scenario: Exported method pattern
- **WHEN** funcs содержит `["Service.[A-Z]*"]`
- **THEN** Service.Run разрешён, Service.run запрещён

#### Scenario: Whole-string glob behavior
- **WHEN** funcs содержит `["[A-Z]*"]`
- **THEN** Service.run тоже совпадает, так как шаблон проверяет начало всей квалифицированной строки

### Requirement: Filename prefix placeholders

`${public_prefix}` и `${private_prefix}` SHALL разворачиваться для конкретного файла в declaration glob. Суффикс .go и не буквенно-цифровые разделители SHALL удаляться; первая буква SHALL фиксироваться в верхнем/нижнем регистре, последующие буквы SHALL допускать оба регистра. Суффиксный `*` SHALL добавляться только явно.

#### Scenario: Foo bar filename
- **WHEN** basename равен foo_bar.go
- **THEN** public-prefix равен `F[oO][oO][bB][aA][rR]`, private-prefix — `f[oO][oO][bB][aA][rR]`

#### Scenario: Exact name and helpers
- **WHEN** funcs содержит `${public_prefix}` и `${private_prefix}*` для foo_bar.go
- **THEN** FooBar и fooBarHelper разрешены, FooBarHelper не разрешается первым шаблоном

#### Scenario: Filename receiver binding
- **WHEN** funcs содержит `${public_prefix}.*` для service.go
- **THEN** Service.Run допускается, Repository.Run не допускается

#### Scenario: Invalid empty prefix
- **WHEN** после нормализации filename нет пригодного начального буквенного символа, а правило использует prefix
- **THEN** выдаётся layout-prefix уровня error, без превращения подстановки в разрешающий всё шаблон

## REMOVED Requirements

### Requirement: Declaration kinds and visibility
**Reason**: Группы exported/unexported заменены едиными категориями и квалифицированными методами.
**Migration**: Использовать types/vars/consts/funcs непосредственно в layout.

### Requirement: Name filters and diagnostics
**Reason**: Неограниченные omitted allow и declaration deny mappings заменены deny-by-default списками.
**Migration**: Каждое разрешение указать явно в соответствующем списке.

### Requirement: Declaration permissions are not exemptions
**Reason**: Старый контракт включал удалённые signatures и binding проверки.
**Migration**: Независимость действующих политик задаётся новым independent policy enforcement.
