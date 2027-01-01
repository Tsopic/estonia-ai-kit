package api

import (
	"bytes"
	"errors"
	"net/url"
	"strconv"
	"time"
)

// The portal's list of accounts contains current balances. Use it for ID
// resolution only, never as the opening or closing balance of a statement.
func (c *Client) statementQuery(company, account, from, to string) (*settlements, string, error) {
	if !validDay(from) || !validDay(to) || from > to {
		return nil, "", errors.New("supply an inclusive --from and --to range in YYYY-MM-DD order")
	}
	if account == "" {
		return nil, "", errors.New("--account requires a prepayment account type")
	}
	p, err := c.openSettlements(company)
	if err != nil {
		return nil, "", err
	}
	var list []struct {
		ID   int    `json:"prepayAccountId"`
		Type string `json:"prepayAccountTypeCode"`
	}
	if err = p.data("/prepay/account/all", &list); err != nil {
		return nil, "", err
	}
	var id int
	for _, a := range list {
		if a.Type != account {
			continue
		}
		if id != 0 || a.ID <= 0 {
			return nil, "", errors.New("ambiguous or invalid prepayment account")
		}
		id = a.ID
	}
	if id == 0 {
		return nil, "", errors.New("prepayment account type not found. Check emta balance")
	}
	q := url.Values{"accountId": {strconv.Itoa(id)}, "transactionStartDate": {from}, "transactionEndDate": {to}, "direction": {"B"}}
	return p, "?" + q.Encode(), nil
}

const transactionsPath = "/prepay/account/transaction/"

func (c *Client) StatementPDF(company, account, from, to string) ([]byte, error) {
	p, q, err := c.statementQuery(company, account, from, to)
	if err != nil {
		return nil, err
	}
	b, err := p.read(settlementsAPI+transactionsPath+"pdf"+q, "application/pdf")
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(b), []byte("%%EOF")) {
		return nil, errors.New("invalid or incomplete e-MTA statement PDF")
	}
	return b, nil
}

func (c *Client) Statement(company, account, from, to string) (*PrepaymentStatement, error) {
	p, q, err := c.statementQuery(company, account, from, to)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		TransactionDate     string
		TransactionTypeCode string
		ClaimDescription    string
		Description         string
		Amount              EUR
	}
	if err = p.data(transactionsPath+"search"+q, &rows); err != nil {
		return nil, err
	}
	result := &PrepaymentStatement{Company: company, Account: account, From: from, To: to, Currency: "EUR",
		Columns: []string{"Transaction type", "Claim", "Description"}, Transactions: make([]PrepaymentTransaction, 0, len(rows))}
	for _, row := range rows {
		date := transactionDay(row.TransactionDate)
		if !validDay(date) || date < from || date > to || row.Amount == "" {
			return nil, errors.New("missing amount or invalid transaction date in e-MTA statement")
		}
		result.Transactions = append(result.Transactions, PrepaymentTransaction{
			Date: date, Amount: string(row.Amount), Kind: prepaymentKind(row.TransactionTypeCode),
			Cells: []string{row.TransactionTypeCode, row.ClaimDescription, row.Description},
		})
	}
	return result, nil
}

// A calendar date already denotes a portal day. For timestamps, apply the
// Tallinn time zone before checking the inclusive statement period.
func transactionDay(value string) string {
	if validDay(value) {
		return value
	}
	loc, err := time.LoadLocation("Europe/Tallinn")
	if err != nil {
		return ""
	}
	stamp, err := time.Parse(time.RFC3339, value)
	if err != nil {
		stamp, err = time.ParseInLocation("2006-01-02T15:04:05", value, loc)
	}
	if err != nil {
		return ""
	}
	return stamp.In(loc).Format(time.DateOnly)
}
