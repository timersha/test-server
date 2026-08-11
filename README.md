# Запуск сервера:
 - docker compose up --build

# Пересборка серверной части:
 - docker compose build --no-cache subscription_server

# Упрощенная проверка проекта
 - В папке postman экспортирован JSON из postman с приготовленными запросами.
 - В папке scripts есть bash скрипт для предзаполнения базы данных.
 - Так же настроена миграция с предзаполнением базы данных.

# Скриптом test_cases_crud.sh можно вызвать подготовленные методы API через curl:
 - ./test_cases_crud.sh get_subscriptions - получить список подписок
 - ./test_cases_crud.sh get_subscription - получить подписку
 - ./test_cases_crud.sh create_subscription - создать подписку
 - ./test_cases_crud.sh update_subscription - обновить подписку
 - ./test_cases_crud.sh delete_subscription - удалить подписку
 - ./test_cases_crud.sh sum_case1 - получить список подписок по фильтру
 - ./test_cases_crud.sh sum_case2 - получить список подписок по фильтру без указания названия подписки
 - ./test_cases_crud.sh sum_case3 - получить список подписок без start_date (ошибка)
 - ./test_cases_crud.sh sum_case4 - получить список подписок без user_id (ошибка)
 - ./test_cases_crud.sh sum_case5 - получить список подписок с неправильным интевалом дат (ошибка)
 - ./test_cases_crud.sh sum_case6 - получить список подписок с невалидным JSON (ошибка)

# Если нет прав на исполнение скрипта:
 - cmod +x ./scripts/test_cases_crud.sh
