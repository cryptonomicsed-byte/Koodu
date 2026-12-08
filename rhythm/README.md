# Rhythm service

This folder answers a ritual day and a gate. It does not move money, sign an event, or talk to a relay.

You name the clock. The service does not choose one.

| Clock name | Where the formula lives | Sabbath |
| --- | --- | --- |
| `block780000` | `src/time/sacred_time.jl` | Weekday 6, counting days from block 780,000 |
| `block0` | `btc-time.js` | Weekday 6, counting days from block 0 |
| `utc_saturday` | Civil UTC date | Saturday. The block height is ignored |

At height 780864 the two block clocks disagree: `block780000` says Saturday, `block0` says Thursday. Both answers stay labeled.

The old guess that sets "now" to block 780000 plus the seconds since 14 Nov 2023 is not in this folder. Pass a height, or a unix time for the UTC clock.

## What it answers

- A new agent is held on a Sabbath gate or a Void gate.
- Ending an agent on a Void gate locks funds and does not name a payee.
- A jubilee reset is only marked ready on the jubilee gate. No balance is forgiven here.
- An action is held on the Sabbath unless it is settle, audit, or reflect.
- A Void gate holds any action that carries an amount.
- Debt collection is held on the jubilee gate.
- On an Access² gate, a short tithe figure is a hold. The figure is compared, not collected.

`ValueMoved` on every decision is 0.

## What stays where it was

`src/time/sacred_time.jl` stays the reference calendar. The wallet and the tithe lines stay in Julia. `btc-time.js` and `spiral-calendar.js` stay. The Rust action gate is a different program and is not in this repo. `koodu_clock.py` and `okf_now.py` are not added here.

The JavaScript Nostr adapter is still in the repo root so the old tests can be compared. The Go copy is `nostr.go`. It builds unsigned events only.

## Tests

```
go test ./...
```

Run that from this folder. No relay and no keys.
