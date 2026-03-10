package main

// Account tracks its balance from journal entries.
// The balance is always computed from entries -- never stored directly.
type Account struct {
	name    string
	kind    string
	entries []*Entry
}

func NewAccount(name, kind string) *Account {
	return &Account{name: name, kind: kind}
}

func (a *Account) Name() string { return a.name }
func (a *Account) Kind() string { return a.kind }

func (a *Account) Balance() int {
	total := 0
	for _, e := range a.entries {
		if e.DebitAccount() == a {
			total += e.Amount()
		} else if e.CreditAccount() == a {
			total -= e.Amount()
		}
	}
	return total
}

func (a *Account) addEntry(e *Entry) {
	a.entries = append(a.entries, e)
}

func (a *Account) Entries() []*Entry {
	out := make([]*Entry, len(a.entries))
	copy(out, a.entries)
	return out
}
