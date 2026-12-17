package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUserAuthAndSessions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	u, err := s.UpsertAdmin(ctx, "Admin@Example.com", "Steve", "supersecret123")
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "admin@example.com" || !u.IsSuperuser || !u.IsActive {
		t.Fatalf("unexpected user: %+v", u)
	}

	if _, err := s.AuthenticateUser(ctx, "admin@example.com", "wrong"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for bad password, got %v", err)
	}
	if _, err := s.AuthenticateUser(ctx, "missing@example.com", "supersecret123"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for missing user, got %v", err)
	}

	authed, err := s.AuthenticateUser(ctx, "ADMIN@example.com", "supersecret123")
	if err != nil || authed.ID != u.ID {
		t.Fatalf("auth failed: %v", err)
	}

	tok, err := s.CreateSession(ctx, u.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSessionUser(ctx, tok)
	if err != nil || got.ID != u.ID {
		t.Fatalf("session lookup failed: %v", err)
	}

	if err := s.SetUserActive(ctx, u.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSessionUser(ctx, tok); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected deactivated user session to be rejected, got %v", err)
	}
	if _, err := s.AuthenticateUser(ctx, "admin@example.com", "supersecret123"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected deactivated user login to fail, got %v", err)
	}
}

func TestAdminBookAndPageCRUD(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	id, err := s.CreateBook(ctx, BookInput{
		Title:       "Draft Book",
		Slug:        "draft-book",
		Description: "First draft.",
		IsPublished: false,
		Tags:        []string{"Golf", "History"},
	})
	if err != nil {
		t.Fatal(err)
	}

	pub, err := s.ListBooks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pub) != 0 {
		t.Fatalf("draft book leaked into public list: %d", len(pub))
	}

	all, err := s.ListAllBooks(ctx)
	if err != nil || len(all) != 1 || len(all[0].Tags) != 2 {
		t.Fatalf("unexpected admin books: %+v, err=%v", all, err)
	}

	if err := s.UpdateBook(ctx, id, BookInput{
		Title:       "Published Book",
		Slug:        "draft-book",
		Description: "Ready.",
		IsPublished: true,
		Tags:        []string{"Golf"},
	}); err != nil {
		t.Fatal(err)
	}

	pub, err = s.ListBooks(ctx)
	if err != nil || len(pub) != 1 || pub[0].Title != "Published Book" {
		t.Fatalf("expected updated public book, got %+v, err=%v", pub, err)
	}

	if err := s.UpsertPage(ctx, "about", "About", "Updated bio."); err != nil {
		t.Fatal(err)
	}
	p, err := s.GetPage(ctx, "about")
	if err != nil || p.Body != "Updated bio." {
		t.Fatalf("unexpected page: %+v, err=%v", p, err)
	}

	if err := s.DeleteBook(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetBookByID(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}
