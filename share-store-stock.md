# How to Share Your Store's Stock with MUCHI

**English** · [Español](share-store-stock.es.md)

If you run a card store and want its offers to appear on MUCHI, you can
share your inventory through Moxfield lists or your website. This guide
explains what information to prepare so the integration can be evaluated.

Sources are integrated into the MUCHI API. The frontend displays their
results; it has no store registration form and does not import inventories
directly. Confirm the availability of each integration with the service maintainers.

## Option 1: Moxfield Lists

Prepare links to the lists representing the inventory you want to publish.
They must be readable without signing into your account.

Include this information:

- Store name and list links.
- Available quantity of each card and, where relevant, edition, language,
  condition and finish.
- Currency and pricing method: state whether you use a reference price,
  an exchange rate or another rule. Describe separate rules for regular
  and foil cards when applicable.
- Store link or a channel where someone can inquire and buy.
- How often you update the lists and how you record sold-out products.

Clarify whether quantities represent available stock or simply the contents
of a reference list. A list alone neither sets a sale price nor guarantees
that its cards are available.

Share this information when requesting integration. The team must confirm
how the API will read the lists and represent prices and purchase links.

## Option 2: Your Website

Share your store's address and some product links that identify their
variants. If you have a catalog or stock API, include its documentation
and an example response without credentials.

Useful information for each offer:

| Field | What it should represent |
| --- | --- |
| Card | Name and, if available, a stable identifier. |
| Variant | Edition, finish, condition and language. |
| Price | Sale amount and currency. |
| Stock | Available quantity or availability status for that variant. |
| Link | Page where the offer can be viewed or purchased. |

If your site exposes an API, explain how to search for a card, page through
the catalog and recognize a sold-out product. Include request limits and
any authentication requirements.

If you only have product pages, share examples with and without stock.
The team will evaluate whether reliable queries are possible and which
adapter the API needs. Compatibility with every platform is not assumed.

## Request Integration

Open a request in the [Project Issues](https://github.com/metaliaw/muchi/issues)
with your store name, chosen option and the information above. If you
cannot access the repository, coordinate through the contact channel where
MUCHI was shared with you.

Do not include passwords or tokens in the request. If integration requires
a credential, arrange delivery through a private channel and restrict its
permissions to reading the inventory you want to share.

Before considering integration complete, check with the team that prices,
variants, availability and links match your store. Agree on how to
communicate changes to your lists or website.

## What People Searching for Your Cards Will See

MUCHI displays offers received from the API, including store, price,
currency, stock status and link. Purchases are completed outside MUCHI
through the offer link. Keeping inventory current helps prevent sold-out
cards and outdated prices from appearing.

[Back to the README](README.md).
