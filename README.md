# 78E
78E - virtual stack-based execution machine

## СONTENTS

- RU/Русская
    - что это и для чего
    - пример команд
    - когда билд
    - список на будущее
- US


### RU
## ЧТО ЭТО
Виртуальная машина (интерпритатор) легкого стекового байт кода. Разрабатывается для других проектов, например вашего языка.
---
## пример [78E]
```
push 10
push ~s
push +
push ~s
push 10
push ~s
push =
push ~s
push 20
push ~n
print stack
print stack
print stack
print stack
print stack
print stack
print stack
print stack
print stack
print stack

выход : 10 + 10 = 20
```
--- 
## Когда билд?
примерная дата ALPHA BUILD не DEV зима 27го [0.27.A]

---
## СПИСОК 
- [x] РАЗРАБОТКА ЧЕРНОВИКА
- [ ] ЦИКЛЫ 
- [ ] ФУНКЦИИ
- [ ] МОДУЛИ
- [ ] CABI