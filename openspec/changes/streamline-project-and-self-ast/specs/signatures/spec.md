## REMOVED Requirements

### Requirement: Independent visibility groups
**Reason**: Имена проверяются едиными списками без групп видимости.
**Migration**: Использовать types/vars/consts/funcs в layout.

### Requirement: Receiver presence policy
**Reason**: Отдельное требование наличия receiver не поддерживается.
**Migration**: Различать функции и методы через Name и Receiver.Name.

### Requirement: Parameter and result allow lists
**Reason**: Signature inputs/outputs не входят в текущий контракт.
**Migration**: Проверять source imports и при необходимости named AST layers, без обещания API type allow lists.

### Requirement: Named type matching
**Reason**: Разрешения именованных типов сигнатур не являются действующей политикой.
**Migration**: Использовать текущие policies с их документированными границами.

### Requirement: Type unwrapping and non-recursive containers
**Reason**: Отдельный signature type analysis отсутствует.
**Migration**: Не рассчитывать на signature-разворачивание контейнеров.
