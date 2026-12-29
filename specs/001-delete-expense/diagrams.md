# Diagrams

## Life of an Expense

```mermaid
stateDiagram-v2
    state "Listed" as Listed
    state "Deleted, undo available" as Deleted

    [*] --> Listed: add
    Listed --> Deleted: delete
    Deleted --> Listed: undo, back to the same position
    Deleted --> [*]: another Expense is deleted
    Deleted --> [*]: the application closes
```

At most one Expense is in "Deleted, undo available" at a time. An action that is refused or cannot be saved changes no state.
