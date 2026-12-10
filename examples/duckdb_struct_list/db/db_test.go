//go:build examples

package transactions

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/google/go-cmp/cmp"
)

func TestDuckDBStructList(t *testing.T) {
	ctx := context.Background()

	sdb, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer sdb.Close()

	schema, err := os.ReadFile("../schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sdb.ExecContext(ctx, string(schema)); err != nil {
		t.Fatal(err)
	}

	if _, err := sdb.ExecContext(ctx, `
		INSERT INTO transactions VALUES
		('t1', [{'type': 'charge', 'amount': 100}, {'type': 'refund', 'amount': 25}]),
		('t2', [{'type': '', 'amount': 0}, NULL, {'type': NULL, 'amount': NULL}, {'type': 'fee', 'amount': NULL}]),
		('t3', []),
		('t4', NULL)
	`); err != nil {
		t.Fatal(err)
	}

	q := New(sdb)

	// Parameter binding preserved for []map[string]any.
	if err := q.InsertTransaction(ctx, InsertTransactionParams{
		ID: "t5",
		Items: []map[string]any{
			{"type": "credit", "amount": int32(42)},
		},
	}); err != nil {
		t.Fatalf("InsertTransaction failed: %v", err)
	}

	txns, err := q.ListTransactions(ctx)
	if err != nil {
		t.Fatalf("ListTransactions failed: %v", err)
	}

	strPtr := func(s string) *string { return &s }
	int32Ptr := func(n int32) *int32 { return &n }

	type expectedTxn struct {
		ID    string
		Items []*TransactionItem
	}
	var got []expectedTxn
	for _, tx := range txns {
		got = append(got, expectedTxn{ID: tx.ID, Items: tx.Items.Get()})
	}
	want := []expectedTxn{
		{
			ID: "t1",
			Items: []*TransactionItem{
				{Type: strPtr("charge"), Amount: int32Ptr(100)},
				{Type: strPtr("refund"), Amount: int32Ptr(25)},
			},
		},
		{
			// Distinguish zero-valued struct, SQL NULL list element, and non-NULL struct with NULL fields.
			ID: "t2",
			Items: []*TransactionItem{
				{Type: strPtr(""), Amount: int32Ptr(0)},
				nil,
				{Type: nil, Amount: nil},
				{Type: strPtr("fee"), Amount: nil},
			},
		},
		{
			ID:    "t3",
			Items: []*TransactionItem{},
		},
		{
			ID:    "t4",
			Items: nil,
		},
		{
			ID: "t5",
			Items: []*TransactionItem{
				{Type: strPtr("credit"), Amount: int32Ptr(42)},
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("ListTransactions mismatch (-want +got):\n%s", diff)
	}

	// Explicitly assert pointer identity between NULL element and all-NULL-fields element in t2.
	t2Items := txns[1].Items.Get()
	if t2Items[1] != nil {
		t.Fatalf("expected SQL NULL list element at t2[1] to be nil, got %#v", t2Items[1])
	}
	if t2Items[2] == nil || t2Items[2].Type != nil || t2Items[2].Amount != nil {
		t.Fatalf("expected non-nil struct with nil fields at t2[2], got %#v", t2Items[2])
	}

	items, err := q.GetTransactionItems(ctx, "t1")
	if err != nil {
		t.Fatalf("GetTransactionItems failed: %v", err)
	}
	if diff := cmp.Diff(want[0].Items, items.Get()); diff != "" {
		t.Fatalf("GetTransactionItems mismatch (-want +got):\n%s", diff)
	}

	// Underscored, punctuated, digit-leading, and nested struct fields.
	if _, err := sdb.ExecContext(ctx, `
		INSERT INTO events VALUES
		('e1', [
			{'user_id': 7, 'first-name': 'Ada', '2nd': 9, 'meta': {'note': 'hello'}},
			{'user_id': NULL, 'first-name': NULL, '2nd': NULL, 'meta': NULL}
		])
	`); err != nil {
		t.Fatal(err)
	}
	events, err := q.ListEvents(ctx)
	if err != nil {
		t.Fatalf("ListEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	wantEntries := []*EventEntry{
		{
			UserID:    int32Ptr(7),
			FirstName: strPtr("Ada"),
			Field_2nd: int32Ptr(9),
			Meta:      &EventEntryMeta{Note: strPtr("hello")},
		},
		{
			UserID:    nil,
			FirstName: nil,
			Field_2nd: nil,
			Meta:      nil,
		},
	}
	if diff := cmp.Diff(wantEntries, events[0].Entries.Get()); diff != "" {
		t.Fatalf("ListEvents entries mismatch (-want +got):\n%s", diff)
	}

	// Ad-hoc literal struct list query.
	adhoc, err := q.ListAdhocItems(ctx)
	if err != nil {
		t.Fatalf("ListAdhocItems failed: %v", err)
	}
	if len(adhoc) != 1 {
		t.Fatalf("expected 1 adhoc row, got %d", len(adhoc))
	}
	wantAdhoc := []*ListAdhocItemsEntry{
		{Type: strPtr("refund"), Amount: int32Ptr(10)},
	}
	if diff := cmp.Diff(wantAdhoc, adhoc[0].Get()); diff != "" {
		t.Fatalf("ListAdhocItems mismatch (-want +got):\n%s", diff)
	}

	// Unnamed struct metadata falls back to map[string]any.
	entries, err := q.MapEntries(ctx)
	if err != nil {
		t.Fatalf("MapEntries failed: %v", err)
	}
	wantEntriesFallback := []map[string]any{
		{"key": "a", "value": int32(1)},
		{"key": "b", "value": int32(2)},
	}
	if diff := cmp.Diff(wantEntriesFallback, entries.Get()); diff != "" {
		t.Fatalf("MapEntries mismatch (-want +got):\n%s", diff)
	}

	// Query-side nullability preserved when table-sourced columns become nullable
	// while reusing the model's struct-list element type and preserving direct scalars.
	if _, err := sdb.ExecContext(ctx, `
		INSERT INTO receipts VALUES
		(1, 't1', 'paid', 100, [{'type': 'charge', 'amount': 100}])
	`); err != nil {
		t.Fatal(err)
	}
	directReceipts, err := q.ListReceiptsDirect(ctx)
	if err != nil {
		t.Fatalf("ListReceiptsDirect failed: %v", err)
	}
	wantLines := []*ReceiptLine{{Type: strPtr("charge"), Amount: int32Ptr(100)}}
	if len(directReceipts) != 1 ||
		directReceipts[0].Label != "paid" ||
		directReceipts[0].Amount != 100 ||
		cmp.Diff(wantLines, directReceipts[0].Lines.Get()) != "" {
		t.Fatalf("ListReceiptsDirect mismatch: got %+v (%+v)", directReceipts, directReceipts[0].Lines.Get())
	}

	joined, err := q.ListTransactionsWithReceipts(ctx)
	if err != nil {
		t.Fatalf("ListTransactionsWithReceipts failed: %v", err)
	}
	if len(joined) != 5 {
		t.Fatalf("expected 5 joined rows, got %d", len(joined))
	}
	if !joined[0].Label.Valid || joined[0].Label.String != "paid" ||
		!joined[0].Amount.Valid || joined[0].Amount.Int32 != 100 ||
		cmp.Diff(wantLines, joined[0].Lines.Get()) != "" {
		t.Fatalf("matched joined row 0 mismatch: %+v (%+v)", joined[0], joined[0].Lines.Get())
	}
	for idx := 1; idx < len(joined); idx++ {
		if joined[idx].Label.Valid || joined[idx].Amount.Valid || joined[idx].Lines.Get() != nil {
			t.Fatalf("unmatched joined row %d expected SQL NULL fields, got %+v (%+v)", idx, joined[idx], joined[idx].Lines.Get())
		}
	}
}
