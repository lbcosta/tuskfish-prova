# Delete an expense

Goal: An expense typed wrong or entered twice makes the list and the total wrong, and today the application offers no way to remove it. The person needs to remove that one expense so that the list and the total are right again.

For the user: You can now delete an expense that was entered by mistake, and undo it if you delete the wrong one.

## Stories

- US-01: As the person who tracks the expenses, I want to delete one expense that I entered by mistake, so that the list and the total are right again.
- US-02: As the person who tracks the expenses, I want to undo a deletion, so that deleting the wrong expense does no harm.

## Constraints

- CON-01: Each expense in the list has its own button "Excluir". One click deletes the expense at once, without asking for confirmation, and shows the updated list.
- CON-02: A deletion only ever removes the expense whose button was clicked, even when the page is out of date, the application restarted after the page was opened, or another expense has the same description and value.
- CON-03: Requests to delete an expense or to undo a deletion are refused when they come from another site.
- CON-04: Only the last deletion can be undone. The undo stays available until it is used, another expense is deleted or the application closes. Adding expenses does not end it, and neither does an attempt to delete that is refused or fails.
- CON-05: While the undo is available, the page shows above the list the text "Gasto excluído: " followed by the description and the value of the deleted expense, as in "Gasto excluído: Pão: R$ 7,50", and a button "Desfazer". When it is not available, neither appears.
- CON-06: An undo puts the expense back in the position it had before, as if the deletion had not happened, and shows the updated list.
- CON-07: Once the application closes, nothing of a deleted expense stays stored.
- CON-08: A refusal or an error opens a page with only the message, as already happens when adding an expense.
- CON-09: If saving a deletion or an undo fails or is interrupted, the expenses saved before it stay intact.

## Out of scope

- Editing an expense. The person deletes the wrong one and adds it again.
- Deleting several expenses at once.
- Undoing any deletion before the last one, or undoing after the application closes.
- Refusing requests from another site when adding an expense. The application does not do it today, and it will be corrected separately.

## Acceptance criteria

- AC-01 (US-01, functional): Given expenses saved by the previous version of the application, "Pão: R$ 7,50" and "Café: R$ 5,00", when the person clicks "Excluir" on "Pão", then the list has only "Café: R$ 5,00", the page shows "Total: R$ 5,00", "Gasto excluído: Pão: R$ 7,50" and the button "Desfazer". After the application restarts, the list and the total are the same.
- AC-02 (US-01, functional): Given the list "Pão: R$ 7,50", "Café: R$ 5,00" and "Pão: R$ 7,50", in this order, when the person clicks "Excluir" on the last one, then the list shows "Pão: R$ 7,50" and "Café: R$ 5,00", in this order, and "Total: R$ 12,50". The result is the same when the application restarts after the page was opened and before the click.
- AC-03 (US-01, functional): Given the list "Pão: R$ 7,50" and "Café: R$ 5,00" open in two tabs, and "Pão" already deleted in the first, when the person clicks "Excluir" on "Pão" in the second, then the answer has status 422 and the message "este gasto não está mais na lista", and nothing changed: the list has only "Café: R$ 5,00", the total is "Total: R$ 5,00" and the deletion of "Pão" can still be undone.
- AC-04 (US-02, functional): Given the list "Pão: R$ 7,50", "Café: R$ 5,00" and "Leite: R$ 6,00", when the person deletes "Café", adds "Suco" with the value "8,00" and clicks "Desfazer", then the list shows "Pão: R$ 7,50", "Café: R$ 5,00", "Leite: R$ 6,00" and "Suco: R$ 8,00", in this order, and "Total: R$ 26,50", and the button "Desfazer" is gone. After the application restarts, the list and the total are the same.
- AC-05 (US-02, functional): Given a page that still offers to undo the deletion of "Pão", when the person clicks "Desfazer" on it after (a) deleting "Café" in another tab, (b) undoing the deletion of "Pão" in another tab, or (c) restarting the application, then in each case the answer has status 422 and the message "não dá mais para desfazer esta exclusão", and nothing changed: the list and the total stay the same and, in (a), the deletion of "Café" can still be undone. In (c), the page opened after the restart does not show the button "Desfazer".
- AC-06 (US-01, functional): Given the list with only "Pão: R$ 7,50", when the person clicks "Excluir" on it, then the page shows no expense in the list, "Total: R$ 0,00" and "Gasto excluído: Pão: R$ 7,50". After the application restarts, the list is still empty.
- AC-07 (US-02, functional): Given that the expenses cannot be saved, when the person clicks "Excluir" or "Desfazer", then the answer has status 500 and the message "não consegui salvar", and nothing changed: the list, the total, the saved expenses and the undo that was available stay the same. The log has the cause of the failure, without the description or the value of any expense.
- AC-08 (US-01, functional): Given the list "Pão: R$ 7,50" and an available undo of the deletion of "Café: R$ 5,00", when a request from another site tries to delete "Pão" or to undo the deletion of "Café", then the answer has status 403 and the message "pedido recusado: veio de outro site", and nothing changed: the list, the total and the available undo stay the same.
- AC-09 (US-02, functional): Given an expense with the description "<b>Pão</b>" and the value "R$ 7,50", when the person deletes it, then the page shows the text "Gasto excluído: <b>Pão</b>: R$ 7,50" exactly as typed, without bold.
