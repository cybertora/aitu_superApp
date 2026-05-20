# Community Service

Internal-only gRPC microservice for AITU campus community features:
coworking, events, marketplace, lost & found, news, feedback.

## RPCs

| Method | Notes |
|---|---|
| `BookCoworkingSpace(...)` | Acquires Redis distributed lock per (space, day) then writes inside the lock with a pgx Tx |
| `RegisterForEvent(event_id, student_id)` | `SELECT ... FOR UPDATE` capacity check |
| `CreateMarketplaceAd(...)` | Inserts ad with `status='pending_moderation'` |
| `SubmitFeedback(...)` | Persists + publishes `comm.feedback.new` |

## NATS

| Subject | Direction | Effect |
|---|---|---|
| `comm.feedback.new`  | publish   | Admin creates support ticket |
| `fin.payment.success` | subscribe | Marks event registration as paid |

## DB

`community_db`. 8 tables incl. seed data for events & coworking spaces.
