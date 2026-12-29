---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Storm Ports

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-storm-ports/spec/features/storm-ports?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-storm-ports/spec/features/storm-ports?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-storm-ports/spec/features/storm-ports?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-storm-ports/spec/features/storm-ports?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

When a seven is rolled, ports close for the rest of that turn.

## Problem

A player with a two-for-one port trades past every bad roll. On a stormy turn nobody should.

## Behavior

#### REQ: closed-ports

While the current roll is a seven, no port changes a price. The roll stays on the table until the turn ends, so ports open again on the next turn. This applies to the seat whose turn it is, on specialist and generic ports alike.

The bank's four-for-one trade still works. A price from another source, such as a merchant, still works, because it is not a port. Trades between players are not affected.

While ports are closed, everyone sees *Closed this turn* and the name of the rule. Afterwards the game log says *Ports closed*, and the final statistics count *Turns with closed ports*.

## Acceptance Criteria

### AC: every-roll

**Given** no roll or any roll from 2 to 12, a port price or a regular one, and a ready or spent slot, **when** comparing the Lean model with the Starlark rule, **then** all 48 rows agree. Only a port price after a seven is refused. The answer to the game's question agrees for each of those rolls too. The proof covers every whole number, also those that dice cannot show.

### AC: storm-turn

**Given** a player whose settlement is on a wood port, **when** they roll a seven, **then** two wood no longer buy a stone, four wood do, and the player sees why. **When** their next roll is not a seven, **then** two wood buy a stone again.

### AC: bot-games

**Given** the same seeded games between Scouts with and without the rule, **when** they are played to the end, **then** every game finishes. Without the rule some sevens offer port prices. With it none does, and other rolls still do.

## Open Questions

None.

---
*This document follows the https://specscore.org/feature-specification*
