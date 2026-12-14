## REMOVED Requirements

### Requirement: Strict legacy conversion and v2 normalization
**Reason**: Принимается только новый несовместимый формат со строковой версией "draft-01".
**Migration**: Автоматической миграции нет; пользователи вручную создают новый конфиг.

### Requirement: Structural field mapping
**Reason**: Перенос старых scope/mode/binding полей больше не поддерживается.
**Migration**: Описать пути через for/exclude и вложенный layout по новым примерам.

### Requirement: Declaration permission mapping
**Reason**: Нет преобразования legacy allow/exclude declaration modes.
**Migration**: Явно разрешить types/vars/consts/funcs в конечных layout-правилах.

### Requirement: Legacy signature mapping
**Reason**: Signature-политики удалены из архитектурного ядра.
**Migration**: Не переносить receiver/input/output настройки; для методов использовать Receiver.Method.

### Requirement: Semantic migration warnings
**Reason**: Миграция не запускается и не выдаёт compatibility notes.
**Migration**: Несовместимость описывается в release notes draft-01.

### Requirement: Read-only in-memory compatibility
**Reason**: Скрытое чтение старых версий противоречит осознанному разрыву совместимости.
**Migration**: Числовые и строковые 1/2 отклоняются; нужен version "draft-01" и новая структура.

### Requirement: Explicit migration output safety
**Reason**: Команда migrate и её файловый вывод удалены целиком.
**Migration**: Команда недоступна; старый файл сохраняется пользователем вне операции линтера.
