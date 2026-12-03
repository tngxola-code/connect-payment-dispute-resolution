# Payment Dispute Resolution for Amazon Connect

A reference project for a transfer that was debited but hasn't reached the recipient. The customer calls after starting a chat, the wallet and receiving provider have different references, and operations still owes the customer an update. The design gives the agent one dispute, one accountable team and an evidence-backed outcome.

**Delivery status.** The Go decision engine, synthetic demo and automated checks are in this repository. Amazon Connect Cases, Tasks, Lambda wiring and live call validation are implementation milestones described in the design. The demo works entirely in memory with synthetic data.

## Run the sandbox

Requires Go 1.22 or later and uses the standard library.

    go run ./cmd/demo
    go test -race ./...
    go vet ./...

The demo opens a synthetic dispute and repeats the escalation, then applies settlement confirmation, an older pending update and a contradictory reversal. Look for a single case, an audit entry marked stale, and a final manual-review outcome.

## Design

```mermaid
flowchart LR
    Contact["Voice or chat"] --> Connect["Amazon Connect"]
    Connect --> Adapter["Lambda adapter"]
    Adapter --> Service["Go dispute service"]
    Evidence["Provider evidence"] --> Service
    Service --> Store["Dispute and audit store"]
    Connect --> Work["Cases and Tasks"]
```

The diagram shows the target deployment. The Go sandbox implements the dispute state transitions and in-memory storage. The channel adapter, durable storage and agent workspace are covered by the [integration design](docs/amazon-connect.md).

| Failure | Decision | Validation |
| --- | --- | --- |
| Two agents escalate the same transfer | Return the same case and preserve a single creation decision | Concurrent Go test |
| A delayed pending update arrives after confirmation | Preserve the confirmed state and retain the stale update in the audit history | Go test and CLI demo |
| A provider repeats an event | Ignore an exact replay and reject a reused ID with different content | Replay test |
| New evidence contradicts a confirmed outcome | Preserve the evidence and route the dispute for human review | Go test and CLI demo |
| Lambda or its backend is unavailable | Route to an agent without asserting a payment outcome | Planned Connect sandbox call |

## Rollout and evidence

1. Verify one voice and one chat contact attach to the same case after identity verification.
2. Introduce a second queue for merchant settlements. Reuse the outcome contract and configure its operational owner and follow-up policy.
3. Pilot a single legacy IVR queue, review fallback and escalation rates, then widen or restore the original routing.
4. Compare a scripted fragmented workflow with the integrated workflow. Record duplicate cases per dispute, median time to reconstruct the issue, and overdue customer updates. Publish the scenario, sample size and raw observations before claiming an improvement.
