# Domain docs

How engineering skills use this repo's domain documentation.

## Before exploring, read

- **`CONTEXT.md`** at the repo root: the glossary, one section for the core and one per product.
- **`products/<product>.md`** for the product you are touching: scope, entities, record types, permissions and the decisions that shape them.

There are no ADRs. Decisions live in the doc that describes the behaviour; when you change a decision, change that doc in the same PR.

## Use the glossary's vocabulary

When your output names a domain concept (an issue title, a refactor proposal, a hypothesis, a test name), use the term as defined in `CONTEXT.md`. Don't drift to synonyms the glossary avoids.

If the concept you need isn't in the glossary yet, either you're inventing language the project doesn't use (reconsider) or there's a real gap: add the term to `CONTEXT.md` in the same change.

## Flag conflicts with the docs

If your output contradicts a rule in `docs/` or `products/`, say so explicitly rather than silently overriding it, and update the doc if the change goes ahead.
