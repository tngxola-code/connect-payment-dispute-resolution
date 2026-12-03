# Amazon Connect integration design

Verified voice and chat contacts should link to one dispute. Payments Operations remains accountable for the next customer update while the receiving provider investigates.

| Outcome | Contact-flow action |
| --- | --- |
| Verification failed | Route to verification and withhold payment details |
| Pending | Link the contact and share the verified dispute reference |
| Credited or reversed | Communicate the verified result |
| Manual review | Route to Payments Operations with the case reference |
| Lambda timeout or error | Route to fallback without asserting an outcome |

Use Cases for interaction history and Tasks for follow-ups. Keep payment records out of contact attributes and logs.

## Before a live pilot

- Establish a canonical transfer reference and an authority for each payment state. Switch acceptance is insufficient proof of beneficiary credit. The sandbox assumes a normalized settlement feed with monotonic versions.
- Enforce durable uniqueness on tenant, transfer and dispute type. Commit the audit event and follow-up intent together. Validate replay safety against Cases and Tasks independently of the Go engine.
- Keep the customer update deadline independent of the partner SLA. Verify identity and tenant scope before disclosing case details.
- Pilot one queue. Record the original routing, compare fallback and case-linking rates with the baseline, and restore the original routing if the pilot crosses agreed limits. Preserve ownership of open cases.

[Connect Cases](https://docs.aws.amazon.com/connect/latest/adminguide/cases.html) · [Lambda integration](https://docs.aws.amazon.com/connect/latest/adminguide/connect-lambda-functions.html)
