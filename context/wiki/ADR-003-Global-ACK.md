# GLOBAL_ACK delivery — ADR-003

[Русский](ADR-003-Global-ACK-RU)

## Context and decision

The generator declares the origin in BEGIN: after the opcode come TopologyID and NodeID (uint16 BE), followed by RootID and MessageID (16 bytes each). Length including opcode is 37. The generator waits for frame 0x09 with RootID on the same TCP connection.

## Rationale and consequences

ACK returns to the initiator independently of DATA edges. The old BEGIN is incompatible. The draft Go receiver returns on the first ACK; matching RootID currently affects only logging.

## Status

Implemented — verified in a live end-to-end run.
