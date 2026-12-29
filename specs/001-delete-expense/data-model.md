# Data model

## Expense, in the JSON file

The file stays a JSON list, in the order of the page.

| Field | Type | Change |
|---|---|---|
| `id` | text, unique in the file, never reused | new |
| `description` | text | none |
| `cents` | integer | none |

Example: `[{"id":"K3V7…","description":"Pão","cents":750}]`. An empty list is saved as `[]`.

## The last deletion, in memory only

It holds the deleted expense and its position in the list. It is never written to the file, so closing the application ends it.

## Migration

- **Old files:** when `NewServer` finds expenses without `id`, it gives each one a random `id` and saves the file at once with the safe write. Descriptions, values and order stay the same. If the save fails, the application does not start and the old file stays intact.
- **Why at the start:** if the identifiers waited for the first change, a restart between opening the page and clicking would give different ones, and the click would be refused (AC-02).
- **Previous version of the application:** it ignores the unknown field `id` and reads the new file normally. If it saves, it drops the identifiers, and the next start of the new version gives new ones. A page opened before that gets a refusal, never the deletion of another expense.
- **Invalid files:** besides invalid JSON, a file with a repeated `id` is refused and left untouched.

## Files on disk

During a save there is also `<path>.tmp`, mode `0600`, in the same folder. It becomes the file by a rename, or is deleted if the save fails. The next start deletes one left by an interrupted save.
