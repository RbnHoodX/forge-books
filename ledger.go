package main

import "fmt"

// Ledger is a double-entry bookkeeping ledger.
// Every transaction is a journal entry that debits one account and
// credits another by the same amount.
type Ledger struct {
	accounts map[string]*Account
	journal  *Journal
}

func NewLedger() *Ledger {
	return &Ledger{
		accounts: make(map[string]*Account),
		journal:  NewJournal(),
	}
}

func (l *Ledger) CreateAccount(name, kind string) (*Account, error) {
	if _, ok := l.accounts[name]; ok {
		return nil, fmt.Errorf("account %q already exists", name)
	}
	acct := NewAccount(name, kind)
	l.accounts[name] = acct
	return acct, nil
}

func (l *Ledger) GetAccount(name string) (*Account, error) {
	acct, ok := l.accounts[name]
	if !ok {
		return nil, fmt.Errorf("account %q not found", name)
	}
	return acct, nil
}

func (l *Ledger) Accounts() []*Account {
	result := make([]*Account, 0, len(l.accounts))
	for _, a := range l.accounts {
		result = append(result, a)
	}
	return result
}

func (l *Ledger) Post(debitName, creditName string, amount int, memo string) (*Entry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	debit, ok := l.accounts[debitName]
	if !ok {
		return nil, fmt.Errorf("account %q not found", debitName)
	}
	credit, ok := l.accounts[creditName]
	if !ok {
		return nil, fmt.Errorf("account %q not found", creditName)
	}
	entry := NewEntry(debit, credit, amount, memo)
	l.journal.Record(entry)
	return entry, nil
}

func (l *Ledger) JournalEntries() []*Entry {
	return l.journal.Entries()
}

func (l *Ledger) TrialBalance() (int, int) {
	totalDebits := 0
	totalCredits := 0
	for _, e := range l.journal.Entries() {
		totalDebits += e.Amount()
		totalCredits += e.Amount()
	}
	return totalDebits, totalCredits
}
