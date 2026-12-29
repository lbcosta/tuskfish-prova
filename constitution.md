# Constitution

What is right in this project. `AGENTS.md` says how to work in it.

## Purpose

- The application is a toy expense tracker that exists only to try tuskfish.
- It holds made-up data only, never real expenses.
- One person uses it, on their own machine, with a single list of expenses.

## Stack

- Go, with the standard library. A third-party package enters only with an ADR that shows why the standard library is not enough.
- The server renders the HTML. There is no JavaScript.
- Expenses live in one local JSON file. There is no database.

## Code

- All logic lives in the package `app`. A `main` package only reads the configuration and starts the `Server`.
- Money is an integer number of cents. It never passes through a float, not even while reading what the person typed.
- Ambiguous input is refused with a message that says which format is accepted. The application never guesses.
- No error is discarded: the person sees a message without technical details, and the cause of an internal failure goes to the log.
- A failed or interrupted write never damages the previous file.
- If the file of expenses is invalid, the application refuses to start and leaves the file untouched.
- Every version reads the files written by earlier versions, and a test proves it.

## States

- If an entity has states, all its states and transitions live in one table in the code.

## Tests

- Every new or corrected behavior comes with a test.
- Tests use only the public interface of the package, never internal functions.
- Tests write only to temporary directories and never reach the external network.

## Security

- The application listens only on `127.0.0.1`. That is why it has no login.
- Requests that change data are refused when they come from another site.
- Text typed by the person is escaped before it enters the HTML.
- Only the owner can read and write the file of expenses (mode `0600`).
- The log never contains the description or the value of an expense.

## Tenets

Tie-breakers between two good options. The first one that applies decides.

1. **Visible failure before silent degradation:** show the error instead of a partial result.
2. **Reversible before optimal:** in doubt, the option that is easier to undo.
3. **Simple before flexible:** solve today's case, without extensions nobody asked for.
4. **What the project already has before the ideal tool:** a new tool only when the present one does not do.
5. **Explicit before magic:** behavior appears in the code, not in a hidden convention.
