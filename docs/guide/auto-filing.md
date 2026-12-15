# Auto-filing

Auto-filing sets a document's folder, correspondent and type from the words [text recognition](./ocr) finds in it. It runs each time a document's OCR finishes. An admin sets the rules in **Admin → Auto-filing**.

## Rules

Each rule has a kind, a keyword expression and a value:

| Kind | Sets | Applies when |
| --- | --- | --- |
| Filing (Folder) | The folder | The document is in the Inbox. |
| Correspondent | The correspondent | The document has no correspondent yet. |
| Document type | The type | The document has no type yet. |

Rules are checked from top to bottom. For each kind, the first rule that matches wins. One run can therefore set a folder, a correspondent and a type together. Use the arrows to change the order.

Auto-filing never overwrites what a document already has. A document outside the Inbox keeps its folder, and a document with a correspondent or type keeps it.

## Keyword expressions

An expression looks like this:

```text
(invoice and "electric company") or electricity
```

- `and`, `or` and `not` work in any letter case. `not` binds tighter than `and`, which binds tighter than `or`, so `a or not b and c` means `a or ((not b) and c)`. Parentheses group terms and change that order.
- Wrap a phrase that contains spaces in double quotes, such as `"electric company"`. Line breaks in the OCR text count as spaces, so a phrase split across two lines still matches.
- Matching ignores letter case. It is a plain substring match: `tax` also matches `taxi`. Accents are not ignored, so `café` does not match `cafe`.
- Keywords are matched against the OCR text only, not the title or tags.
- An expression with an unclosed quote or parenthesis, or a missing keyword, cannot be saved.

## When it runs

- Rules run once a document's OCR finishes, including when you press **Run OCR again** on it or change its rotation.
- Saving a rule does not change documents that were already read. Press **Run OCR again** on them to apply it.
- Documents that a watch folder or a Paperless rule files into a folder keep that folder. Their correspondent and type can still be set by rules.
- With OCR turned off, or when a document has no text, nothing is filed.

## Limits

- Up to 200 rules.
- A folder rule needs a folder that exists, is not Trash or private, and is not the Inbox. If that folder is deleted or made private later, the rule is shown with a warning and skipped. Fix or remove it before you save again.
- A type rule needs a document type that exists. Deleting the type makes the rule show a warning in the same way.
