# Refuse a bad value

Goal: Today the application accepts "NaN" as the value of an expense, which ruins the total, and accepts "0,001", which becomes "R$ 0,00". The person needs every value they add to be exactly the one they typed, so that the total can be trusted.

For the user: A value that the application cannot read exactly is now refused, with a message that says how to write it.

## Stories

- US-01: As the person who tracks the expenses, I want a bad value to be refused when I add an expense, so that the list and the total stay right.

## Constraints

- CON-01: The application never rounds or guesses a value. What it cannot read exactly is refused.
- CON-02: A value is written with the digits 0 to 9 and may have cents after one comma or one dot, with one or two digits: "7", "7,5", "7,50" and "7.50" are accepted. There is at least one digit on each side of the comma or dot, so ",50" and "7," are refused. Zeros at the start are accepted: "007,50" is R$ 7,50. Spaces before and after the value are ignored.
- CON-03: Everything else is refused: more than two digits of cents, even when they are zeros; a thousands separator, as in "1.234" and "1.234,56"; a sign or a symbol, as in "+7,50" and "R$ 7,50"; a space in the middle; letters; and an empty value.
- CON-04: The smallest value accepted is R$ 0,01 and the largest is R$ 1000000000,00.
- CON-05: Every refused value gets the same message, whatever the reason: "valor inválido: escreva como 7,50 ou 7.50, sem separador de milhar, de 0,01 a 1000000000,00". As already happens today, it opens in a page with only the message, and a missing description is reported before a bad value.
- CON-06: A refusal changes nothing: the list, the total and the saved expenses stay the same.
- CON-07: Expenses with a bad value that were saved before this feature stay in the list and in the total as they are. The person can delete them with the button "Excluir".

## Out of scope

- Correcting, marking or removing the bad values that are already saved.
- Accepting a thousands separator or the symbol "R$" in the value.
- Keeping what the person typed in the form after a refusal.
- The other known defects of the application, such as accepting requests from another site when adding an expense. They will be corrected separately.

## Acceptance criteria

In the criteria below, "is refused" means that the answer has status 422 and only the message "valor inválido: escreva como 7,50 ou 7.50, sem separador de milhar, de 0,01 a 1000000000,00", and that nothing changed: the list still has only "Pão: R$ 7,50" and the page still shows "Total: R$ 7,50", also after the application restarts.

- AC-01 (US-01, functional): **Get a clear refusal for text that is not a value** Given the list with only "Pão: R$ 7,50", when the person adds "Café" with each of the values "NaN", "Inf", "abc", "1e3", "0x10", "+7,50", "-7,50", "R$ 7,50", "7 50", "７,５０" (full-width digits), an empty value and a value with only spaces, then each one is refused.
- AC-02 (US-01, functional): **Never have a value rounded or guessed** Given the list with only "Pão: R$ 7,50", when the person adds "Café" with each of the values "0,001", "7,505", "7,500", "1.234", "1.234,56", "1,234.56", "7,5,0", ",50", "7,", ".50", "7." and ",", then each one is refused.
- AC-03 (US-01, functional, kept): **Write the cents with a comma or a dot** Given an empty list, when the person adds "Café" with one of the values in the left column, then the list shows "Café" with the value in the right column and the page shows the same value as the total, also after the application restarts. Each value starts from an empty list:
  - "7" gives "R$ 7,00"
  - "7,5" and "7.5" give "R$ 7,50"
  - "7,50", "7.50", "007,50" and " 7,50 " (with spaces around) give "R$ 7,50"
  - "0,29" gives "R$ 0,29"
  - "1234,56" gives "R$ 1234,56"
- AC-04 (US-01, functional): **Add values only within the limits** Given the list with only "Pão: R$ 7,50", when the person adds "Café" with each of the values "0", "0,00", "1000000000,01", "1000000001" and "18446744073709551617", then each one is refused. Starting again from the same list each time, "0,01" is accepted and shows "Café: R$ 0,01" and "Total: R$ 7,51", and "1000000000,00" is accepted and shows "Café: R$ 1000000000,00" and "Total: R$ 1000000007,50".
- AC-05 (US-01, functional, kept): **Delete a bad value saved earlier** Given expenses saved by the previous version of the application, "Pão: R$ 7,50", "Café: R$ -92233720368547758,-8" (typed as "NaN") and "Bala: R$ 0,00" (typed as "0,001"), when the person opens the application, then it starts, the list shows the three expenses with these values and the page shows "Total: R$ -92233720368547750,-58". When the person then clicks "Excluir" on "Café" and on "Bala", the list has only "Pão: R$ 7,50" and the page shows "Total: R$ 7,50".
- AC-06 (US-01, functional, kept): **Hear about a missing description first** Given the list with only "Pão: R$ 7,50", when the person adds an expense with an empty description, or a description with only spaces, together with each of the values "abc" and an empty value, then each answer has status 422 and only the message "informe a descrição", and nothing changed: the list still has only "Pão: R$ 7,50" and the page still shows "Total: R$ 7,50", also after the application restarts.
