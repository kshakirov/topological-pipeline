# ADR-004 — Generator and its runtime

[Русский](ADR-004-Generator-Runtime-RU)

## Context
The test generator combines data production, TCP transport, computation registration, and GLOBAL_ACK reception.

## Decision
The generator is an executable topology node. Its user contract is `type GeneratorFunc func(out chan<- Message)`. The user function chooses the source, cadence, payload and IDs and may block. The runtime does not drive it through nextTuple or control its computation.

The runtime connects over TCP, registers the node, starts the producer, and sends frames. A non-nil RootID opts into tracking: BEGIN before DATA, a pending entry, downstream COMPLETE, and GLOBAL_ACK. With uuid.Nil, send DATA only; there is no tracking.

The target has three independent loops: producer, TCP ACK receiver, and controller. Only the controller owns pending, so no mutex is needed. A matching ACK frees a slot; an unknown ACK leaves state unchanged. The invariant is 0 ≤ |pending| ≤ MaxPending. A full window delays new tracked computations while ACK handling continues; the channel provides backpressure.

## Rationale
Separate user computation from transport and flow control without imposing a data source or execution model.

## Consequences
First extract GeneratorFunc and the runtime while preserving stop-and-wait for the current RootID. Then separate ACK reception, add a MaxPending window, and validate DATA without RootID. MaxPending = 1 preserves stop-and-wait; a larger window allows out-of-order ACKs.

Channel capacities, shutdown, transport errors, mixed streams at capacity, and origin registration before computation remain open.

## Status
Accepted — pending implementation.
