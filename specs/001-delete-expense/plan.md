# Plan: 001-delete-expense

The spec can be built as written. It needs no new package and no change to `go.mod`.

## The central problem

A click must delete exactly the expense whose button was clicked, even with equal expenses, a stale page or a restart (CON-02). Position, or description plus value, cannot guarantee that. So each `Expense` gets an `ID`: random, stored in the file and never reused.

## What each part gains

**`app.go`: `Expense`, `Server`, the page and the handlers**

- `Expense` gains `ID string` with the tag `json:"id"`. `add` fills it with `rand.Text()` from `crypto/rand`. Use a keyed literal there: the present positional one stops compiling.
- `Server` gains `last *deletion`, where `deletion` holds the deleted `Expense` and its `position` (its index in the list). It lives only in memory, which gives CON-07 and the end of the undo at restart. It is nil when no undo is available.
- The table of states required by the constitution goes here, with one row for each arrow in `diagrams.md`:

| event | from | to | refusal |
|---|---|---|---|
| add | gone | listed | |
| delete | listed | deleted | `este gasto não está mais na lista` |
| undo | deleted | listed | `não dá mais para desfazer esta exclusão` |
| another expense deleted | deleted | gone | |
| application closes | deleted | gone | |

  "deleted" means "deleted, undo available", and "gone" also covers "never added". The state of an ID is derived, not stored: `listed` if it is in `s.expenses`, `deleted` if it is the one in `s.last`, otherwise `gone`. The delete and undo handlers read `from` and `refusal` from the table to accept or refuse the request. The other rows have no refusal because no request can ask for them wrongly.

- `POST /expenses/delete` and `POST /expenses/undo` each read the form field `id`. Under `s.mu`, each one:
  1. checks the state against the table and answers 422 with the refusal if it does not match;
  2. builds the new list;
  3. calls `s.save`;
  4. changes `s.last` only after the save worked;
  5. redirects to `/` with 303, as `add` does.
- Build the new list on a copy: `slices.Delete(slices.Clone(s.expenses), i, i+1)` and `slices.Insert(slices.Clone(s.expenses), position, expense)`. Without the clone, `slices.Delete` changes the list in memory even when the save fails. The clone also makes an empty list be saved as `[]`, not `null`.
- The saved position stays valid until the undo: in between, expenses can only be added at the end, because another deletion replaces `s.last`.
- Both routes are wrapped by one `http.CrossOriginProtection` (standard library), with a deny handler that answers 403 and `pedido recusado: veio de outro site`. It runs before the handler, so a request from another site never learns whether an ID exists. Do **not** wrap `POST /expenses` or the whole mux: the spec leaves `add` out.
- One helper answers every failed save with 500 and `não consegui salvar`, and logs the cause with the standard `log` package. It logs only the error, never the list or an expense. `add` uses it too, since today it discards the cause. The Builder covers that with a unit test.

**`file.go` (new file, same package, nothing exported): reading and writing the file**

- Loading:
  1. Read the file. If it is not valid JSON, return the error and touch nothing, as today.
  2. If two expenses have the same non-empty `id`, return an error and touch nothing. The error must not contain a description or a value.
  3. Delete a leftover `<path>.tmp` from an interrupted write. Ignore only "does not exist".
  4. If any expense has no `id`, give it one and save **at once**, before `NewServer` returns. If that save fails, `NewServer` returns the error. Do not create a file when there was none, and do not rewrite one that already has every ID.
- Writing: write the whole list to `<path>.tmp` (same folder, mode `0600`, created with `O_EXCL` after deleting any leftover), `Sync`, `Close`, then `os.Rename` over the file. On any error, delete the temporary file and return the cause. This replaces `os.WriteFile`, which empties the file before writing and so breaks CON-09.
- The temporary name is fixed so that the next start can find and delete a leftover, which could contain a deleted expense (CON-07). If the application is killed in the middle of a write, that leftover stays until the next start.
- Do not sync the folder after the rename. If that step failed, the application would report "not saved" with the file already changed.

`Server.save` keeps its role: write the file, and change `s.expenses` only if that worked.

## The page

`GET /` stays one page. This is the exact markup, which the tests may rely on:

- Above `<ul>`, only while `s.last` is set: `<p>Gasto excluído: Pão: R$ 7,50</p><form method=post action=/expenses/undo><input type=hidden name=id value="ID"><button>Desfazer</button></form>`
- Each expense: `<li>Pão: R$ 7,50<form method=post action=/expenses/delete><input type=hidden name=id value="ID"><button>Excluir</button></form></li>`

The description **and the ID** go through `html.EscapeString`, because the file can be edited by hand.

## How to test

Every test uses `NewServer(path)` and `ServeHTTP`, like `TestAddShowsExpenseAndTotal` and `TestAddRefusesBadInput`, and reuses the helpers `post` and `page`.

- **Click:** get the page, find the form in the wanted `<li>` (or the undo form above `<ul>`), take its `id` and post it to its action. A stale page is an `id` taken earlier and posted later. Expect 303 to `/`, then get the page again.
- **List:** read only what is between `<ul>` and `</ul>`. The notice above it also contains the description and the value, so searching the whole page proves nothing.
- **Restart:** call `NewServer` again with the same path. For AC-02, take the `id` from the first server and post it to the second.
- **File of the previous version:** write this literal text, without `id`: `[{"description":"Pão","cents":750},{"description":"Café","cents":500}]`. Also run "page opened, restart, click" on such a file: it proves that the IDs are saved at the start.
- **Saving fails:** keep the file in a subfolder of `t.TempDir()` and rename that subfolder after `NewServer` returned. Rename it back to check that the file has the same bytes and that a restart shows the same list. This also works as root, where `chmod` does not. Do it for the deletion and for the undo.
- **Log:** capture it with `log.SetOutput`, put the old output back at the end and do not run the test in parallel. Check that it has the cause (`no such file or directory`) and has neither `Pão` nor `7,50`. Do not search for `750`: the random name of the temporary folder can contain it.
- **Interrupted write (CON-09):** make a hard link to the file before a deletion. Afterwards the link must still have the complete old content, which proves that the file was replaced and not rewritten in place. Also check mode `0600` and that no other file is left in the folder.
- **Another site:** send `Sec-Fetch-Site: cross-site`, and in another case only `Origin: http://other.example`. `httptest` uses the host `example.com`, so do not use that one as the other site. A request without either header is accepted, so the present helper `post` keeps working.
- **Refusals:** compare the status and the trimmed body with the exact message, then check the list, the total and the undo.

## Order

AC-01 brings the ID, the loading, the table, the deletion and the notice. AC-04 brings the route of the undo. Until AC-04 is built, the button "Desfazer" appears but leads nowhere, so both must reach `main` in the same pull request. The safe write in `file.go` belongs to AC-07.

## Left alone

`parse` reads the value through a float, which the constitution forbids. It is an existing defect outside this spec and needs its own correction.

## Code seams

- SEAM-01: `POST /expenses/delete with the form field `id`, through Server.ServeHTTP. The result is seen in GET / and after NewServer(path) opens the same file again.`, in app.go, file.go
- SEAM-02: `POST /expenses/undo with the form field `id`, through Server.ServeHTTP. The result is seen in GET / and after NewServer(path) opens the same file again.`, in app.go, file.go

## Criteria

| Criterion | Seam | Depends on |
| --- | --- | --- |
| AC-01 | SEAM-01 | none |
| AC-02 | SEAM-01 | AC-01 |
| AC-03 | SEAM-01 | AC-01, AC-04 |
| AC-04 | SEAM-02 | AC-01 |
| AC-05 | SEAM-02 | AC-04 |
| AC-06 | SEAM-01 | AC-01 |
| AC-07 | SEAM-02 | AC-01, AC-04 |
| AC-08 | SEAM-01 | AC-01, AC-04 |
| AC-09 | SEAM-01 | AC-01 |

## Wide change needed first

None.

## New interfaces and structures

- SEAM-01. One way: A fixed route, POST /expenses/delete, with the ID of the expense in a hidden form field. Another way: No ID: the button sends the position in the list plus a version number of the whole list, and the server refuses the click when the version is not the current one. Choice: The first. The version number would refuse valid clicks, for example after an expense was added in another tab, and it would have to be stored to survive a restart. The hidden field is read like the fields of `add`, and any text in it is safe once escaped.
- SEAM-02. One way: POST /expenses/undo with the ID of the deleted expense in a hidden field. The server compares it with the last deletion it keeps in memory. Another way: The form carries the whole deleted expense and its position, and the server puts back whatever it receives, without keeping anything. Choice: The first. In the second, a stale page could undo an old deletion, undo twice or undo after a restart, which AC-05 forbids, and a changed form could insert anything. An undo without any ID was also ruled out: a stale page would undo the deletion of another expense.
- Expense.ID. One way: A random text from crypto/rand, stored with each expense and given at the start to expenses that have none. Another way: A sequential number, with the next number stored in the file, which changes from a list to an object with two fields. Choice: The first. Without a stored counter, deleting the newest expense and adding another would reuse its number, and a stale page would delete the wrong one. With the counter, the previous version could no longer read the file.
- Server.last (the last deletion). One way: One pointer in memory to the deleted expense and its position, separate from the list. Another way: The deleted expense stays in the list with a mark, and the page, the total and the save skip it. Choice: The first. The mark would keep the position for free, but every reader of the list would have to remember to skip it, and forgetting it once in the save would store a deleted expense, against CON-07.
- Table of states and transitions. One way: A table keyed by event with the state before, the state after and the refusal message. The state is derived from where the expense is, and the handlers read the table to refuse a request. Another way: A `state` field in each expense, changed by one method that looks up pairs of states in the table. Choice: The first. A stored state could disagree with the list and would enter the file. In the first, the table decides the refusals, so it is not just documentation.

## Technical notes of the maintainer

None.

## Hard to undo, without an ADR

None.

## Refactors and chores

None.

## New packages

None.

## MCP servers

None.

## Tie-breaks

- If the identifiers given to an old file cannot be saved, the application refuses to start, instead of running with identifiers that exist only in memory. Tenet: Visible failure before silent degradation. With identifiers only in memory, the buttons of an open page would stop working after a restart, and nobody would know why.
- Two expenses with the same identifier make the file invalid, instead of one of them silently getting a new identifier. Tenet: Visible failure before silent degradation. The application itself never writes such a file, so the person should know that something else changed it.
- The file stays a list, with one more field in each expense, instead of becoming an object with a counter. Tenet: Reversible before optimal. The previous version still reads the file, so going back needs no conversion.
- Use http.CrossOriginProtection from the standard library to refuse other sites, instead of a secret token in each form. Tenet: What the project already has before the ideal tool. The standard library already does the check. A token would need code of our own, and it would have to be stored for an open page to work after a restart.
