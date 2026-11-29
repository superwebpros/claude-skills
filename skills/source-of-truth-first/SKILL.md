---
name: source-of-truth-first
description: How to change a shared fact without leaving copies that disagree. Use whenever a change alters a fact that more than one place repeats, such as a price, plan or tier, seat count, term or duration, refund window, product or company name, date or deadline, or URL, even when the request only names one page ("change the price on the landing page"). Covers finding the canonical doc and changing it first, searching every consumer (pages, shared content modules, config, structured data, analytics, ads, emails), and listing what you can't change as open items.
metadata:
  author: superwebpros
  version: "1.0"
---

# Source of truth first

A fact that lives in two places will soon be wrong in one of them. When a request changes a shared fact, the request is about the **fact**, not the one page it names. "Change the price on the landing page" means: change the price where it is owned, then make every place that shows it agree, or say plainly which places still don't.

This is not overreach. Changing only the named page is what creates the defect.

## 1. Find the canonical source

Look in this order:
1. The repo's root and folder `AGENTS.md` / `CLAUDE.md` / `README.md` for a line like "single source of truth for X", "canonical", or "owned by".
2. A knowledge, docs or `offers`/`plans`/`pricing` folder with a doc for this product or topic.
3. A shared config or content module that pages import (for example a `config.json` or `offers.ts` the page reads).

If there is a canonical doc **and** a shared module, the doc is the truth and the module is the first consumer. If you can't find any canonical source, say so in the PR and treat the shared module as the owner.

## 2. Change the canonical source in the first commit

Make the first commit the canon change alone: the new value, plus a dated line recording what changed and who asked ("<date>: price changed from A to B, per <request/issue>"). Keep the old history lines; records are append-only. Everything else follows in later commits, so the history shows the fact moved first and the copies followed.

## 3. Search for every consumer

Grep the whole repo, not only the folder you were sent to. Search every form the value takes:

- Formatted: `$49`, `49.00`, `49/mo`, `€49`
- Bare numbers in code and data: `49`, `"49"`, `price: 49`
- Minor units: `4900` (cents), and the old value in words ("forty-nine")
- Names, terms and dates the same way: old name, abbreviations, old date in each format used
- Identifiers tied to the old value (a product id, a price id, a plan key)

Check each kind of consumer:
- Pages, templates, partials, and their tests
- Shared content modules and config the pages import, and every *other* importer of them
- Structured data and meta tags (JSON-LD `price`, Open Graph, sitemaps)
- Analytics and tracking (event values, tier or plan keys, conversion values)
- Thank-you, receipt, checkout and confirmation pages
- Emails and message templates (transactional, sequences, newsletters)
- Ad copy, social drafts, scripts, sales decks
- Things outside the repo that the repo only references: the payment link or product in the billing system, live ads, scheduled sends

## 4. Change each one, or list it

For every hit, do exactly one of these:
- **Change it** to read from the owner (preferred) or to the new value.
- **List it** as an open item in the PR: path:line (or the system name), what it still says, and why you didn't change it (outside the repo, needs a human decision, no access).

Don't change history: logs, changelogs, field notes, past invoices or receipts, dated decision records that say what was true then. Those are correct as written. A page or message that states what a specific buyer paid (receipt, order confirmation, purchase history) is history too: list it, don't change it.

Leave analytics keys or plan ids alone if renaming them would split old and new data; list them with the trade-off instead.

## 5. Typed-in facts are a defect

A page with the price, name or date typed into it, when a config or module should own it, is a bug. When you touch that page, point it at the owner. If that refactor is too big for this change, update the literal and list "hard-coded copy of <fact> at <path:line>" as an open item. Don't add a new hard-coded copy.

## 6. Say what the fact change does in the real world

If the fact is money, mail, access, or a deadline, put a **Live effects** line in the PR: what a customer will see, be charged, be sent, or be allowed after merge, and what must change outside the repo first (for example: "the payment link still charges the old price; replace it before merge or buyers pay the old amount"). If something outside the repo must change first, keep the PR in draft until a human confirms it is done.

## PR section

```
## Fact changed
<fact>: <old> -> <new>. Canonical source: <path> (first commit <sha>).

## Consumers
Changed: <path>, <path>, ...
Open (not changed): <path:line or system> - still says <old> - <why>
Searched for: <the patterns you grepped>
```

## Rationalizations to reject

| You think | Reality |
|---|---|
| "They only asked for the landing page." | They asked for the fact to change. A page that disagrees with checkout, ads or the doc is the bug. |
| "Editing the canon doc exceeds my request." | Leaving it stale makes it contradict the page the moment you merge. Change it first. |
| "My grep for `$49` came back clean." | Search bare numbers, cents, words, ids, and other folders. JSON-LD and analytics don't use `$`. |
| "Payment links, live ads and sent emails aren't in the repo, so not my concern." | You can't change them, but you must list them. They are where customers meet the fact. |
| "I'll just type the new value into the page." | That adds another copy to drift. Point the page at the owner, or list the hard-coded copy. |
| "The shared module feeds another page; safer not to touch it." | Then the two pages disagree. Change it and check the other page, or list it as open. |
