# When MUCHI Buys

**English** · [Español](when-muchi-buys.es.md)

September 2026 · a plan spoken aloud, not a date

Today MUCHI sells nothing. It compares offers, builds a cart in pesos and leaves
you at each store's door; you make the purchase yourself, once per store,
with your details and your card. That works, and it is not broken.

But it is a strange ending to a good search. MUCHI has just read twelve stores
for you, and the reward is a list of twelve tabs. **We want MUCHI to buy**:
choose the cart once, pay once, and receive the cards together. We are working
on it, and this document explains how far we have got — less far than it
sounds — and what remains unresolved.

## The MUCHI Dollar Already Said It

The [MUCHI Dollar](../README.md#the-muchi-dollar) is not the market exchange
rate. It is a commercial rate, and its components have been written into
[`bff/config/rates.defaults.yaml`](../bff/config/rates.defaults.yaml) from the start:

> the cost of bringing in the card, and the margin for the intermediaries who
> will make the purchase **when MUCHI buys**.

That "when" was not decoration. The number is sized for a MUCHI that buys,
rather than one that only compares. That is why it does not follow the day's
dollar rate: it pays for an operation, beyond the currency conversion.

Today those intermediaries are people. Someone enters the store, fills out
the form, pays, waits and forwards the purchase. That makes the number what it is.

## The Plan: Agents

The idea is to automate that part with agents: programs that complete each
store's checkout — navigate the form, confirm the variant, pay and retrieve
the receipt — instead of a person doing it twelve times.

This is not an exotic idea; it is the same work, done by something that does
not get tired at the fifth store. It is also the cost component with the most
room to change, because it is the only one that currently grows with the
number of stores.

**We are still examining the implementation and costs.** That is literally
the current state. No agent is running, no store purchase has been made this
way, and we do not yet know how much it costs.

## What Remains Unresolved

- The cost of an agent per purchase. Navigating a checkout is not free; if an
  agent costs more than the person it replaces, there is nothing to automate.
  That number decides the whole project.
- A partially completed purchase. Twelve stores, eleven payments succeed and
  one fails. A mistaken comparator costs you a visit; a mistaken buyer leaves
  you out of pocket with half a list. This answer matters more than speed.
- Payments and credentials. Buying requires payment methods and shipping
  details. Where they live, who sees them and what is stored are security
  decisions, and cannot be rushed.
- The stores. Buying for you differs from linking to a store. A store may
  want either one without the other, and we should ask.
- Where the cost belongs. If an agent is cheaper than a person, does the MUCHI
  Dollar go down, or do the savings pay for something else? If charged
  separately, is it a visible service fee in the cart, outside the rate?

That last question deserves a clear explanation. It is why this document exists.

## Costing, Now and Later

Today the cart total has three visible components:

| Component | Source |
| --- | --- |
| Card Price | What the store publishes, in its currency. |
| Shipping | One charge per store, not per card. |
| Exchange Rate | The MUCHI Dollar, when an offer arrives in dollars without its own rate. |

A MUCHI that buys adds another component: **the cost of making the purchase**.
The open question is whether that cost stays inside the rate, where it is
hidden today, or becomes visible under its own name.

We lean toward the latter. A number covering two different things is hard to
discuss: if the MUCHI Dollar rises, nobody knows whether bringing the card or
buying it became more expensive. Separating them makes the price longer to
read and much easier to defend.

That is a preference, not a decision. Once decided, it will be written here
and the README will change.

## What We Do Not Promise

There is no date or waiting list. None of this is half built and waiting for
a button. If tomorrow we decide the costs do not work, the plan falls through,
and this document will explain why. That is the other half of its purpose.

Meanwhile, MUCHI compares and you still make the purchase. What you see in
the cart is what you pay at the stores.

[Back to the README](../README.md).
