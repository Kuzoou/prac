## БИБЛИОТЕКА API ##

# Все команды на добавление, удаление, измненения -  лучше выполнять в CMD во избежании ошибок! 
# Команды на проверку общей информации (пинг сервера, список книг, список читателей) можно объявить нажав на соотвествующую ссылку.

# НАЧАЛО РАБОТЫ -------------------+
|                                  |
|                                  |
[   go run cmd/server/main.go      ] 

# ПРОВЕРКА СЕРВЕРА------------------------+
|                                         |
|                                         |
[   curl http://localhost:8080/health     ]--- Ожидаемый ответ: {"время":"(ДАТА)","статус":"ok"}


# +---РАБОТА С КНИГАМИ---+

[создание книги:]
 curl -X POST http://localhost:8080/books -H "Content-Type: application/json" -d "{\"title\":\"Название книги\",\"author\":\"Автор книги\",\"isbn\":\"ISBN книги\",\"year\":год }"                  

[информация о всех книгах]
 curl http://localhost:8080/books

[информация о конкретной книге]
 curl http://localhost:8080/books/IDкниги

[изменить информацию о конкретной книге]
 curl -X PUT http://localhost:8080/books/IDкниги -H "Content-Type: application/json" -d "{\"title\":\"Новое название\",\"author\":\"Новый автор\",\"isbn\":\"Новый номер\",\"year\":новый год}"

[удалить книгу]
 curl -X DELETE http://localhost:8080/books/IDкниги

# +---РАБОТА С ЧИТАТЕЛЯМИ И ВЫДАЧА КНИГ---+

[создать читателя]
 curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d "{\"name\":\"Имя\",\"email\":\"Почта\"}" 

[информация о всех читателях]
 curl http://localhost:8080/users

[информация о конкретном читателе]
 curl http://localhost:8080/users/IDчитателя 

[обновить информацию о читателе]
 curl -X PUT http://localhost:8080/users/IDчитателя -H "Content-Type: application/json" -d "{\"name\":\"Новое имя\",\"email\":\"Новая почта\"}"

[удалить читателя]
 curl -X DELETE http://localhost:8080/users/IDчитателя

[выдать книгу читателю]
 curl -X POST http://localhost:8080/issues -H "Content-Type: application/json" -d "{\"BookID\":\"IDкниги\",\"UserID\":\"IDчитателя\",\"issue_date\":\"гггг-мм-чч\",\"due_date\":\"гггг-мм-чч\"}"

+ issue_date - дата выдачи 
+ due_date - дата требуемой сдачи

[просмотреть книги у читателя]
 curl http://localhost:8080/users/IDчитателя/books

[возврат книги]
 curl -X POST http://localhost:8080/returns -H "Content-Type: application/json" -d "{\"BookID\":\"IDкниги\",\"UserID\":\"IDчитателя\",\"return_date\":\"гггг-мм-чч\"}"














