## REMOVED Requirements

### Requirement: Strict legacy conversion and v2 normalization
**Reason**: Текущий загрузчик принимает только draft-01 и не выполняет преобразования.
**Migration**: Создавать конфигурацию текущей схемы; compatibility API отсутствует.

### Requirement: Structural field mapping
**Reason**: Преобразование снятых полей не входит в текущий контракт.
**Migration**: Описывать выбор через for/exclude и вложенный layout.

### Requirement: Declaration permission mapping
**Reason**: Текущие declaration lists задаются непосредственно в layout.
**Migration**: Явно разрешать types/vars/consts/funcs.

### Requirement: Legacy signature mapping
**Reason**: Отдельная signature-политика не поддерживается.
**Migration**: Использовать квалифицированные имена методов и независимые imports/ast policies.

### Requirement: Semantic migration warnings
**Reason**: Преобразование не запускается и не выдаёт compatibility notes.
**Migration**: Использовать актуальный справочник текущей схемы.

### Requirement: Read-only in-memory compatibility
**Reason**: Неподдерживаемая версия отклоняется без загрузки совместимого представления.
**Migration**: Создавать draft-01 документ вручную.

### Requirement: Explicit migration output safety
**Reason**: Команда преобразования отсутствует в текущем CLI.
**Migration**: Для канонизации валидного YAML использовать --format; не рассчитывать на преобразование схем.
