# Plan: 002-reject-bad-amount

The whole change sits behind one function that already exists, `parse(text string) (int, error)` in `app.go`. Its signature and its only caller, `(*Server).add`, stay the same. There is no new route, type, file or package.

### What `app.go` gains

**`parse` reads the value as text and never through a float.** Replace the body, which uses `strconv.ParseFloat`, with these steps:

1. Trim the text with `strings.TrimSpace`, as today.
2. Match it against one package-level pattern, `valuePattern = regexp.MustCompile("^([0-9]+)(?:[,.]([0-9]{1,2}))?$")`. Go's `$` without the `m` flag matches only at the end of the text, and `[0-9]` does not match full-width digits. The pattern alone refuses every value of AC-01 and AC-02.
3. Join the digits into a number of cents, still as text: the first group followed by the second group filled with zeros on the right to exactly two digits. "7" becomes "700", "7,5" becomes "750" and "007,50" becomes "00750".
4. Convert it with `strconv.Atoi`. Refuse if there is an error (the number does not fit, as with "18446744073709551617"), or if the result is below 1 or above `maxCents = 100_000_000_000` (R$ 1000000000,00). Nothing is multiplied, so nothing can overflow before the limit is checked.

**One fixed refusal.** All refusals return the same package-level error, with exactly this text: `valor inválido: escreva como 7,50 ou 7.50, sem separador de milhar, de 0,01 a 1000000000,00`. Do not wrap or log the error of `Atoi`: it contains what the person typed, and the log must never hold a value.

`maxCents` does not fit the `int` of a 32-bit machine, so the build fails there. This is accepted (see the tie-breaks): do not add an `int64` conversion or a build tag for it.

### What does not change

- `add` already checks the description before the value, answers 422 with only the message, and calls `save` only after both checks. This covers CON-05 and CON-06.
- `file.go` stays as it is. The rule applies only when an expense is added. Do not validate values in `read` or `load`, because CON-07 needs bad values saved earlier to open, be listed and be deleted.
- `money` stays as it is, including the odd text it gives for negative cents, which AC-05 expects.
- The form of the page stays as it is.

### How to test

There is one seam, the `Server` used as a browser does: `NewServer` with a file in a temporary directory, then requests through `ServeHTTP`. Tests observe the status, the body, the list and the total, and call `NewServer` again on the same path for a restart. They never call `parse`.

- The closest tests are in `acceptance_001_test.go`. Its helpers can be reused: `newPath`, `start`, `add`, `checkPage`, `checkRefusal`, `deleteButton`, `clickAccepted`, plus `post` from `app_test.go`.
- Send values through `url.Values`, as `post` does. In a hand-written body, the `+` of "+7,50" would arrive as a space and the value would be accepted.
- Use one subtest per value, each with its own file, so that one wrong acceptance does not hide another.
- For AC-05, write the file by hand in the format of the current version, which has identifiers: `[{"id":"a","description":"Pão","cents":750},{"id":"b","description":"Café","cents":-9223372036854775808},{"id":"c","description":"Bala","cents":0}]`. Do not create it by adding "NaN". After each click the page also shows the notice of the deletion, so pass that notice to `checkPage`: "Gasto excluído: Café: R$ -92233720368547758,-8", then "Gasto excluído: Bala: R$ 0,00".
- `TestAddRefusesBadInput` in `app_test.go` expects the old message "valor inválido". The Tester updates it to the new message together with the acceptance tests, because the Builder cannot change existing tests.
- Tests are in the package `app` and share its names, so they must not declare `valuePattern` or `maxCents`.

### What fails before the change

- AC-01, AC-02 and the refusals of AC-04 fail today, because of the message and, for some values, because the value is accepted.
- AC-03, AC-05, AC-06 and the two accepted values of AC-04 already pass today. Their tests protect behavior that the new `parse` must keep, so passing from the start is correct.

The criteria do not depend on each other, but they share `parse`: whoever builds the first one should write the complete function.

## Code seams

- SEAM-01: `Server, opened with NewServer(path) and used through ServeHTTP: POST /expenses, POST /expenses/delete and GET /`, in app.go

## Criteria

| Criterion | Seam | Depends on |
| --- | --- | --- |
| AC-01 | SEAM-01 | none |
| AC-02 | SEAM-01 | none |
| AC-03 | SEAM-01 | none |
| AC-04 | SEAM-01 | none |
| AC-05 | SEAM-01 | none |
| AC-06 | SEAM-01 | none |

## Wide change needed first

None.

## New interfaces and structures

None.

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

- Describe the accepted format with one regular expression of the standard library, instead of a hand-written loop over the characters. Tenet: 3. Simple before flexible. Both refuse the same values with the same message and are equally easy to undo, so tenets 1 and 2 do not separate them. The expression states the whole format in one line, while the loop needs a branch for each case.
- Keep strings.TrimSpace, which also ignores tabs and other blank characters around the value, instead of trimming only the plain space. Tenet: 4. What the project already has before the ideal tool. Blanks around the value never change which value was typed, so nothing is guessed, and tenets 1 to 3 do not separate the options. The application already trims the description and the value this way.
- Keep cents as int and let the build fail on a 32-bit machine, instead of lowering the limit there or adding a check while the application runs. Tenet: 1. Visible failure before silent degradation. The largest value, in cents, does not fit a 32-bit int. A build that stops shows the problem at once, while today such a machine would store a wrong value without warning.
