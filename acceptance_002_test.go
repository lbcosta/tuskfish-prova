package app

import (
	"net/url"
	"os"
	"strconv"
	"testing"
)

// Acceptance tests of specs/002-reject-bad-amount. They reuse the helpers of
// acceptance_001_test.go and app_test.go.

// wantValueRefusal is the message of CON-05, the same for every refused value.
const wantValueRefusal = "valor inválido: escreva como 7,50 ou 7.50, sem separador de milhar, de 0,01 a 1000000000,00"

// checkAddIsRefused tries to add an expense to a list that has only
// "Pão: R$ 7,50". It expects status 422 with only this message, and the same
// list and total as before, also after a restart.
func checkAddIsRefused(t *testing.T, description, value, wantMessage string) {
	t.Helper()
	path := newPath(t)
	s := start(t, path)
	add(t, s, "Pão", "7,50")

	w := post(t, s, "/expenses", url.Values{"description": {description}, "value": {value}})

	checkRefusal(t, w, 422, wantMessage)
	checkPage(t, s, []string{"Pão: R$ 7,50"}, "Total: R$ 7,50", "")
	checkPage(t, start(t, path), []string{"Pão: R$ 7,50"}, "Total: R$ 7,50", "")
}

func TestF002AC01RefusesTextThatIsNotAValue(t *testing.T) {
	for _, value := range []string{
		"NaN", "Inf", "abc", "1e3", "0x10", "+7,50", "-7,50", "R$ 7,50", "7 50",
		"７,５０", // full-width digits
		"",
		"   ",
	} {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			checkAddIsRefused(t, "Café", value, wantValueRefusal)
		})
	}
}

func TestF002AC02RefusesValueThatWouldBeRoundedOrGuessed(t *testing.T) {
	for _, value := range []string{
		"0,001", "7,505", "7,500", "1.234", "1.234,56", "1,234.56", "7,5,0",
		",50", "7,", ".50", "7.", ",",
	} {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			checkAddIsRefused(t, "Café", value, wantValueRefusal)
		})
	}
}

func TestF002AC03AcceptsCentsAfterCommaOrDot(t *testing.T) {
	for _, tc := range []struct{ value, wantExpense, wantTotal string }{
		{"7", "Café: R$ 7,00", "Total: R$ 7,00"},
		{"7,5", "Café: R$ 7,50", "Total: R$ 7,50"},
		{"7.5", "Café: R$ 7,50", "Total: R$ 7,50"},
		{"7,50", "Café: R$ 7,50", "Total: R$ 7,50"},
		{"7.50", "Café: R$ 7,50", "Total: R$ 7,50"},
		{"007,50", "Café: R$ 7,50", "Total: R$ 7,50"},
		{" 7,50 ", "Café: R$ 7,50", "Total: R$ 7,50"},
		{"0,29", "Café: R$ 0,29", "Total: R$ 0,29"},
		{"1234,56", "Café: R$ 1234,56", "Total: R$ 1234,56"},
	} {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			path := newPath(t)
			s := start(t, path)

			add(t, s, "Café", tc.value)

			checkPage(t, s, []string{tc.wantExpense}, tc.wantTotal, "")
			checkPage(t, start(t, path), []string{tc.wantExpense}, tc.wantTotal, "")
		})
	}
}

func TestF002AC04AcceptsValuesOnlyWithinTheLimits(t *testing.T) {
	for _, value := range []string{"0", "0,00", "1000000000,01", "1000000001", "18446744073709551617"} {
		t.Run("refuses "+strconv.Quote(value), func(t *testing.T) {
			checkAddIsRefused(t, "Café", value, wantValueRefusal)
		})
	}

	for _, tc := range []struct{ value, wantExpense, wantTotal string }{
		{"0,01", "Café: R$ 0,01", "Total: R$ 7,51"},
		{"1000000000,00", "Café: R$ 1000000000,00", "Total: R$ 1000000007,50"},
	} {
		t.Run("accepts "+strconv.Quote(tc.value), func(t *testing.T) {
			s := start(t, newPath(t))
			add(t, s, "Pão", "7,50")

			add(t, s, "Café", tc.value)

			checkPage(t, s, []string{"Pão: R$ 7,50", tc.wantExpense}, tc.wantTotal, "")
		})
	}
}

func TestF002AC05DeletesBadValuesSavedByPreviousVersion(t *testing.T) {
	path := newPath(t)
	// What the previous version saved for "7,50", "NaN" and "0,001". It is
	// written by hand because the application no longer accepts the last two.
	saved := `[{"id":"a","description":"Pão","cents":750},{"id":"b","description":"Café","cents":-9223372036854775808},{"id":"c","description":"Bala","cents":0}]`
	if err := os.WriteFile(path, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}

	s := start(t, path)

	checkPage(t, s,
		[]string{"Pão: R$ 7,50", "Café: R$ -92233720368547758,-8", "Bala: R$ 0,00"},
		"Total: R$ -92233720368547750,-58", "")

	clickAccepted(t, s, deleteButton(t, page(s), 2))
	checkPage(t, s, []string{"Pão: R$ 7,50", "Bala: R$ 0,00"}, "Total: R$ 7,50",
		"Gasto excluído: Café: R$ -92233720368547758,-8")

	clickAccepted(t, s, deleteButton(t, page(s), 2))
	checkPage(t, s, []string{"Pão: R$ 7,50"}, "Total: R$ 7,50", "Gasto excluído: Bala: R$ 0,00")
}

func TestF002AC06ReportsMissingDescriptionBeforeBadValue(t *testing.T) {
	for _, description := range []string{"", "   "} {
		for _, value := range []string{"abc", ""} {
			t.Run("description "+strconv.Quote(description)+" and value "+strconv.Quote(value), func(t *testing.T) {
				checkAddIsRefused(t, description, value, "informe a descrição")
			})
		}
	}
}
