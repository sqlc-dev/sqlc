//go:build examples

package booktest

import (
	"context"
	"database/sql"
	"os"
	"slices"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
)

func TestBooks(t *testing.T) {
	ctx := context.Background()

	// DuckDB runs in the process: an empty data source is a database in
	// memory that lives as long as the connection.
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(schema)); err != nil {
		t.Fatal(err)
	}

	dq := New(db)

	// create an author
	a, err := dq.CreateAuthor(ctx, "Unknown Master")
	if err != nil {
		t.Fatal(err)
	}

	// create transaction
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	tq := dq.WithTx(tx)

	// save a book without a reissue, so its enum is NULL
	now := time.Now()
	b1, err := tq.CreateBook(ctx, CreateBookParams{
		AuthorID:  a.AuthorID,
		Isbn:      "1",
		Title:     "my book title",
		BookType:  BookTypeFICTION,
		Year:      2016,
		Available: now,
		Tags:      []string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if b1.BookType != BookTypeFICTION || b1.ReissuedAs.Valid {
		t.Errorf("first book is %q, reissued as %+v", b1.BookType, b1.ReissuedAs)
	}

	// save a book with one
	b2, err := tq.CreateBook(ctx, CreateBookParams{
		AuthorID:   a.AuthorID,
		Isbn:       "2",
		Title:      "the second book",
		BookType:   BookTypeNONFICTION,
		ReissuedAs: NullBookType{BookType: BookTypeFICTION, Valid: true},
		Year:       2016,
		Available:  now,
		Tags:       []string{"cool", "unique"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if b2.BookType != BookTypeNONFICTION || !b2.ReissuedAs.Valid || b2.ReissuedAs.BookType != BookTypeFICTION {
		t.Errorf("second book is %q, reissued as %+v", b2.BookType, b2.ReissuedAs)
	}

	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	// update the title and tags
	err = dq.UpdateBook(ctx, UpdateBookParams{
		BookID: b2.BookID,
		Title:  "changed second title",
		Tags:   []string{"cool", "disastor"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// change the ISBN as well
	err = dq.UpdateBookISBN(ctx, UpdateBookISBNParams{
		BookID: b1.BookID,
		Isbn:   "NEW ISBN",
		Title:  "never ever gonna finish, a quatrain",
		Tags:   []string{"someother"},
	})
	if err != nil {
		t.Fatal(err)
	}

	titled, err := dq.BooksByTitleYear(ctx, BooksByTitleYearParams{
		Title: "changed second title",
		Year:  2016,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(titled) != 1 || !slices.Equal(titled[0].Tags.Get(), []string{"cool", "disastor"}) {
		t.Errorf("books by title: %+v", titled)
	}

	// find books by their type, and by a list of types
	nonfiction, err := dq.BooksByType(ctx, BookTypeNONFICTION)
	if err != nil {
		t.Fatal(err)
	}
	if len(nonfiction) != 1 || nonfiction[0].BookID != b2.BookID {
		t.Errorf("nonfiction books: %+v", nonfiction)
	}
	typed, err := dq.BooksByTypes(ctx, "[FICTION, NONFICTION]")
	if err != nil {
		t.Fatal(err)
	}
	if len(typed) != 2 {
		t.Errorf("books of either type: %+v", typed)
	}

	// find a book with either "cool" or "someother" tag
	tagged, err := dq.BooksByTags(ctx, []string{"cool", "someother"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tagged) != 2 {
		t.Errorf("tagged books: %+v", tagged)
	}

	// get the second book and delete it
	b, err := dq.GetBook(ctx, b2.BookID)
	if err != nil {
		t.Fatal(err)
	}
	if err := dq.DeleteBook(ctx, b.BookID); err != nil {
		t.Fatal(err)
	}
}
