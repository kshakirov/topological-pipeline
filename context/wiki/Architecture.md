# Go architecture

[Русский](Architecture-RU)

The generator registers with Elixir, sends BEGIN and DATA, then reads GLOBAL_ACK on the same TCP connection. The worker sends COMPLETE with children; the sink completes without children. The full path was verified live.

[ADR-003](ADR-003-Global-ACK)

## Reference

- [Split Node](Split-Node)
- [TCP Wire v1](TCP-Wire-v1)
- [Terminology](Terminology)
