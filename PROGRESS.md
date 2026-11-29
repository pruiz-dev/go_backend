# PROGRESS: Go Backend (subtracker)

## Текущее состояние
- **Активный этап:** Этап 1 — Рождение `subtracker`
- **Активный модуль:** `01_cli_calculator`
- **Текущий тикет:** `ticket_03` (Пакетный подсчёт нескольких подписок в цикле (`for`))
- **Статус:** Готово

## Что уже работает в `subtracker/`
- Инициализирован Go-модуль `subtracker` ([go.mod](file:///home/dima/Antigravity_projects/go_backend/subtracker/go.mod)).
- Консольный CLI-калькулятор в [main.go](file:///home/dima/Antigravity_projects/go_backend/subtracker/main.go) и [subscription.go](file:///home/dima/Antigravity_projects/go_backend/subtracker/subscription.go): интерактивный ввод подписок в цикле `for` с безопасным парсингом цены (`inputPrice`), валидация, расчёт `weekly`/`monthly`/`yearly`, обнуление неактивных подписок и итоговая сводная таблица.

## Замечания с ревью / на доработке
- Нет.

## Слабые места (для повторения через `/quiz`)
- Пока нет.

## Журнал последних сессий
- Репозиторий пересобран под формат Project-First + Offer-First. Готовы к первому тикету.
- Завершён `ticket_01` (`01_cli_calculator`): проект инициализирован, табличный вывод и расчёт стоимости работают.
- Завершён `ticket_02` (`01_cli_calculator`): добавлены периоды оплаты, валидация и расчёт через `if`/`switch`.
- Завершён `ticket_03` и модуль `01_cli_calculator`: реализован интерактивный CLI-калькулятор в цикле `for` с итоговой сводкой.