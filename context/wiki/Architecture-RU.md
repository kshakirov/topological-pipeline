# Архитектура Go

[English](Architecture)

Генератор регистрируется в Elixir, отправляет BEGIN и DATA, затем читает GLOBAL_ACK на том же TCP-соединении. Worker отправляет COMPLETE с потомками, sink — без потомков. Сквозной прогон подтверждён.

[ADR-003](ADR-003-Global-ACK-RU)

## Справочные страницы

- [Split Node](Split-Node)
- [TCP Wire v1](TCP-Wire-v1)
- [Терминология](Terminology)
