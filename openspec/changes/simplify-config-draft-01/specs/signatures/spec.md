## REMOVED Requirements

### Requirement: Independent visibility groups
**Reason**: Отдельные signatures и exported/unexported группы удалены.
**Migration**: Использовать единые funcs-списки layout без signature-политик.

### Requirement: Receiver presence policy
**Reason**: Требование наличия/отсутствия receiver не входит в новое ядро.
**Migration**: Обычные функции и методы различаются сопоставляемыми именами Name и Receiver.Name.

### Requirement: Parameter and result allow lists
**Reason**: Inputs/outputs проверки и связанные диагностики удалены.
**Migration**: Import-политика проверяет source dependencies, но не обещает ограничения API-типов.

### Requirement: Named type matching
**Reason**: Для сигнатур больше не выполняется разрешение именованных типов.
**Migration**: Типовые графы и generic arguments остаются вне архитектурного линтинга.

### Requirement: Type unwrapping and non-recursive containers
**Reason**: Нет signature type analysis, поэтому правила разворачивания типов не применяются.
**Migration**: Не рассчитывать на прежние проверки pointers/slices/arrays или исключения контейнеров.
