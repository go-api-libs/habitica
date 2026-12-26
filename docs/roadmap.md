# Roadmap

Work not yet done in this module.

- **Record the calls that never were.** 147 calls return a `DataResponse`,
  whose `Data` is empty: Habitica's documentation does not say what they
  answer with. Outside debug mode, each returns an error for any data in the
  answer, although Habitica did what it was asked.
- **Lists recorded only empty.** Their items are empty objects, so an answer
  with an item in one fails to decode outside debug mode: `webhooks`,
  `pinnedItemsOrder`, `unpinnedItems`, the invitations to guilds and parties,
  the inbox's `blocks`, the cards received and a few others.
- **What `CreateChallenge` sends.** Its `challenge` can hold nothing yet, and
  so can the `options` of a webhook.
