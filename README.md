# Storm Ports for Hextlers

**When a seven is rolled, ports close for the rest of that turn.**

## [Play it in your browser](https://hextlers.com/play/github.com/sneat-games/hextlers-ext-storm-ports)

No account and nothing to install. Send the link to a friend to play the same rule.

You own the wood port, so two wood usually buy you any other card. Then you roll a seven. The port shuts: this turn the bank wants four wood, as it does from everyone else. On the next turn your port is open again.

- The four-for-one trade with the bank still works.
- A merchant's price still works, because a merchant is not a port.
- Trades between players do not change.

The game tells everyone when ports close and why. At the end it shows each player's turns with closed ports, and in how many of them they held a port.

## A small rule, written three times

This is also an example to copy for your own rule. It is three short files:

| File | What it says |
| --- | --- |
| [Specification](spec/features/storm-ports/README.md) | The rule in plain language, with examples that must hold. |
| [Starlark policy](pack/storm.star) | The rule the game runs. The game asks "are ports open?" and gives it only the current roll. It cannot see hands or change the match. |
| [Lean model](pack/Storm.lean) | The same rule again, for a proof: only a port price after a seven is refused, for every roll. |

The [manifest](pack/manifest.json) names the event and the statistic that the game records. The tests compare the policy with the Lean model in all 48 cases, and its answer to the game for every roll.

## Play it in a terminal

Build the [Hextlers command-line tool](https://github.com/sneat-games/hextlers-go/blob/main/docs/local-play.md#play-with-your-own-rule), then run it with this repository's `pack` folder:

```sh
hextler play -extension path/to/hextlers-ext-storm-ports/pack
```

It needs the `match.house-rules@1` interface, from Standard pack revision 20, and combines with Farm, Iron World and Guilds & Knights.

[How to share your own rule](https://github.com/sneat-games/hextlers/blob/main/docs/extensions.md#share-a-house-rule)

## Check a change

Run `bash check.sh` with Go 1.27.3, Lean 4.36.0 and Specs Core CLI 0.68.1. Change the specification, policy, model, pack revision and tests together. Whole games are tested in the [game engine](https://github.com/sneat-games/hextlers-go).

Licensed under [AGPL-3.0-only](LICENSE).
