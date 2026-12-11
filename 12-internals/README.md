# 12. Внутренности Go

Понимание того, как Go работает под капотом, отличает senior-разработчика от middle. Этот раздел не про экзотику - знание модели памяти помогает избегать гонок, знание планировщика объясняет непредсказуемое поведение горутин, рефлексия нужна для фреймворков и инструментов.

---

## Содержание

| Тема | Папка |
|------|-------|
| Модель памяти Go | [12.1-memory-model](12.1-memory-model/) |
| Планировщик горутин: M:N threading | [12.2-scheduler](12.2-scheduler/) |
| Рефлексия: reflect и interface{} под капотом | [12.3-reflection](12.3-reflection/) |
| Кодогенерация: go generate, stringer, mockgen | [12.4-codegen](12.4-codegen/) |
| Пакет unsafe: когда правила не работают | [12.5-unsafe](12.5-unsafe/) |

Задания к урокам главы - в репозитории [`go-course-tasks-senior`](https://github.com/Go-Courses-Tasks/go-course-tasks-senior), в папке `12-internals/`.
