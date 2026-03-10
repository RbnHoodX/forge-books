package main

// Entry is a double-entry journal entry linking two accounts.
type Entry struct {
	id            int
	debitAccount  *Account
	creditAccount *Account
	amount        int
	memo          string
}

func NewEntry(debit, credit *Account, amount int, memo string) *Entry {
	return &Entry{
		debitAccount:  debit,
		creditAccount: credit,
		amount:        amount,
		memo:          memo,
	}
}

func (e *Entry) ID() int               { return e.id }
func (e *Entry) DebitAccount() *Account { return e.debitAccount }
func (e *Entry) CreditAccount() *Account { return e.creditAccount }
func (e *Entry) Amount() int            { return e.amount }
func (e *Entry) Memo() string           { return e.memo }

// Journal is an append-only journal of double-entry transactions.
type Journal struct {
	entries []*Entry
	counter int
}

func NewJournal() *Journal {
	return &Journal{}
}

// Record appends an entry to the journal and updates both accounts.
// Once called, the entry is committed -- both accounts are modified.
func (j *Journal) Record(entry *Entry) *Entry {
	j.counter++
	entry.id = j.counter
	j.entries = append(j.entries, entry)
	entry.debitAccount.addEntry(entry)
	entry.creditAccount.addEntry(entry)
	return entry
}

func (j *Journal) Entries() []*Entry {
	out := make([]*Entry, len(j.entries))
	copy(out, j.entries)
	return out
}
