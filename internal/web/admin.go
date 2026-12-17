package web

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/JEub/steveeubankspress/internal/store"
)

type adminPageData struct {
	Title     string
	Active    string
	User      store.User
	CSRFToken string
	Error     string
	Notice    string
	Next      string

	Stats      store.AdminStats
	Books      []store.AdminBook
	Book       *adminBookForm
	BookID     int64
	IsNew      bool
	Mentions   []store.CatalogPress
	Press      *adminPressForm
	PressID    int64
	Pages      []store.Page
	Page       *store.Page
	Tags       []store.TagSummary
	Users      []store.User
	UserEmail  string
	UserName   string
	Superuser  bool
}

type adminBookForm struct {
	Title           string
	Subtitle        string
	Slug            string
	Description     string
	CoverImageURL   string
	Publisher       string
	PublicationDate string
	ISBN            string
	PageCount       string
	AmazonURL       string
	BarnesNobleURL  string
	BookshopURL     string
	PublisherURL    string
	AudiobookURL    string
	IsFeatured      bool
	IsPublished     bool
	SortOrder       string
	Tags            string
}

type adminPressForm struct {
	Outlet      string
	Headline    string
	PullQuote   string
	URL         string
	PublishedOn string
	BookID      int64
}

func (s *Server) adminBase(r *http.Request, title, active string) adminPageData {
	u, _ := userFromContext(r.Context())
	tok := sessionTokenFromContext(r.Context())
	return adminPageData{
		Title:     title,
		Active:    active,
		User:      u,
		CSRFToken: s.csrfToken(tok),
		Notice:    r.URL.Query().Get("saved"),
	}
}

func (s *Server) renderAdmin(w http.ResponseWriter, name string, data adminPageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	t, ok := s.adminPages[name]
	if !ok {
		slog.Error("missing admin template", "name", name)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	if err := t.ExecuteTemplate(w, "admin_layout", data); err != nil {
		slog.Error("render admin", "template", name, "err", err)
	}
}

func (s *Server) handleAdminLoginPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		if _, err := s.store.GetSessionUser(r.Context(), c.Value); err == nil {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
	}
	s.renderAdmin(w, "admin_login", adminPageData{
		Title: "Sign in",
		Next:  safeNext(r.URL.Query().Get("next")),
	})
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	email := r.FormValue("email")
	password := r.FormValue("password")
	next := safeNext(r.FormValue("next"))

	user, err := s.store.AuthenticateUser(r.Context(), email, password)
	if errors.Is(err, store.ErrUnauthorized) {
		w.WriteHeader(http.StatusUnauthorized)
		s.renderAdmin(w, "admin_login", adminPageData{
			Title:     "Sign in",
			Error:     "Invalid email or password.",
			Next:      next,
			UserEmail: email,
		})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}

	rawToken, err := s.store.CreateSession(r.Context(), user.ID, sessionTTL)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.setSessionCookie(w, r, rawToken)
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if tok := sessionTokenFromContext(r.Context()); tok != "" {
		if err := s.store.DeleteSession(r.Context(), tok); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.clearSessionCookie(w, r)
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := s.store.GetAdminStats(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Dashboard", "dashboard")
	data.Stats = stats
	s.renderAdmin(w, "admin_dashboard", data)
}

// --- Books ---

func (s *Server) handleAdminBooks(w http.ResponseWriter, r *http.Request) {
	books, err := s.store.ListAllBooks(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Books", "books")
	data.Books = books
	s.renderAdmin(w, "admin_books", data)
}

func (s *Server) handleAdminBookNew(w http.ResponseWriter, r *http.Request) {
	data := s.adminBase(r, "New book", "books")
	data.IsNew = true
	data.Book = &adminBookForm{IsPublished: true, SortOrder: "0"}
	s.renderAdmin(w, "admin_book_form", data)
}

func (s *Server) handleAdminBookCreate(w http.ResponseWriter, r *http.Request) {
	in, form, errMsg := parseBookForm(r)
	if errMsg != "" {
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "New book", "books")
		data.IsNew = true
		data.Book = &form
		data.Error = errMsg
		s.renderAdmin(w, "admin_book_form", data)
		return
	}
	id, err := s.store.CreateBook(r.Context(), in)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "New book", "books")
		data.IsNew = true
		data.Book = &form
		data.Error = "Could not save book: " + err.Error()
		s.renderAdmin(w, "admin_book_form", data)
		return
	}
	http.Redirect(w, r, "/admin/books/"+strconv.FormatInt(id, 10)+"?saved=Book+created.", http.StatusSeeOther)
}

func (s *Server) handleAdminBookEdit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	book, err := s.store.GetBookByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Edit "+book.Title, "books")
	data.BookID = id
	form := bookToForm(book)
	data.Book = &form
	s.renderAdmin(w, "admin_book_form", data)
}

func (s *Server) handleAdminBookUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	in, form, errMsg := parseBookForm(r)
	if errMsg != "" {
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "Edit book", "books")
		data.BookID = id
		data.Book = &form
		data.Error = errMsg
		s.renderAdmin(w, "admin_book_form", data)
		return
	}
	err = s.store.UpdateBook(r.Context(), id, in)
	if errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "Edit book", "books")
		data.BookID = id
		data.Book = &form
		data.Error = "Could not update book: " + err.Error()
		s.renderAdmin(w, "admin_book_form", data)
		return
	}
	http.Redirect(w, r, "/admin/books/"+strconv.FormatInt(id, 10)+"?saved=Book+saved.", http.StatusSeeOther)
}

func (s *Server) handleAdminBookDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	if err := s.store.DeleteBook(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/books?saved=Book+deleted.", http.StatusSeeOther)
}

func parseBookForm(r *http.Request) (store.BookInput, adminBookForm, string) {
	form := adminBookForm{
		Title:           r.FormValue("title"),
		Subtitle:        r.FormValue("subtitle"),
		Slug:            r.FormValue("slug"),
		Description:     r.FormValue("description"),
		CoverImageURL:   r.FormValue("cover_image_url"),
		Publisher:       r.FormValue("publisher"),
		PublicationDate: r.FormValue("publication_date"),
		ISBN:            r.FormValue("isbn"),
		PageCount:       r.FormValue("page_count"),
		AmazonURL:       r.FormValue("amazon_url"),
		BarnesNobleURL:  r.FormValue("barnes_noble_url"),
		BookshopURL:     r.FormValue("bookshop_url"),
		PublisherURL:    r.FormValue("publisher_url"),
		AudiobookURL:    r.FormValue("audiobook_url"),
		IsFeatured:      r.FormValue("is_featured") == "on" || r.FormValue("is_featured") == "1",
		IsPublished:     r.FormValue("is_published") == "on" || r.FormValue("is_published") == "1",
		SortOrder:       r.FormValue("sort_order"),
		Tags:            r.FormValue("tags"),
	}
	if strings.TrimSpace(form.Title) == "" {
		return store.BookInput{}, form, "Title is required."
	}
	if strings.TrimSpace(form.Slug) == "" {
		form.Slug = slugify(form.Title)
	}
	var pageCount *int64
	if strings.TrimSpace(form.PageCount) != "" {
		n, err := strconv.ParseInt(strings.TrimSpace(form.PageCount), 10, 64)
		if err != nil || n < 0 {
			return store.BookInput{}, form, "Page count must be a positive number."
		}
		pageCount = &n
	}
	var sortOrder int64
	if strings.TrimSpace(form.SortOrder) != "" {
		n, err := strconv.ParseInt(strings.TrimSpace(form.SortOrder), 10, 64)
		if err != nil {
			return store.BookInput{}, form, "Sort order must be an integer."
		}
		sortOrder = n
	}

	var tags []string
	for _, part := range strings.Split(form.Tags, ",") {
		if t := strings.TrimSpace(part); t != "" {
			tags = append(tags, t)
		}
	}

	return store.BookInput{
		Title:           form.Title,
		Subtitle:        form.Subtitle,
		Slug:            form.Slug,
		Description:     form.Description,
		CoverImageURL:   form.CoverImageURL,
		Publisher:       form.Publisher,
		PublicationDate: form.PublicationDate,
		ISBN:            form.ISBN,
		PageCount:       pageCount,
		AmazonURL:       form.AmazonURL,
		BarnesNobleURL:  form.BarnesNobleURL,
		BookshopURL:     form.BookshopURL,
		PublisherURL:    form.PublisherURL,
		AudiobookURL:    form.AudiobookURL,
		IsFeatured:      form.IsFeatured,
		IsPublished:     form.IsPublished,
		SortOrder:       sortOrder,
		Tags:            tags,
	}, form, ""
}

func bookToForm(b store.AdminBook) adminBookForm {
	pageCount := ""
	if b.PageCount > 0 {
		pageCount = strconv.FormatInt(b.PageCount, 10)
	}
	return adminBookForm{
		Title:           b.Title,
		Subtitle:        b.Subtitle,
		Slug:            b.Slug,
		Description:     b.Description,
		CoverImageURL:   b.CoverImageURL,
		Publisher:       b.Publisher,
		PublicationDate: b.PublicationDate,
		ISBN:            b.ISBN,
		PageCount:       pageCount,
		AmazonURL:       b.AmazonURL,
		BarnesNobleURL:  b.BarnesNobleURL,
		BookshopURL:     b.BookshopURL,
		PublisherURL:    b.PublisherURL,
		AudiobookURL:    b.AudiobookURL,
		IsFeatured:      b.IsFeatured,
		IsPublished:     b.IsPublished,
		SortOrder:       strconv.FormatInt(b.SortOrder, 10),
		Tags:            strings.Join(b.Tags, ", "),
	}
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// --- Press ---

func (s *Server) handleAdminPress(w http.ResponseWriter, r *http.Request) {
	mentions, err := s.store.ListPress(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Press", "press")
	data.Mentions = mentions
	s.renderAdmin(w, "admin_press", data)
}

func (s *Server) handleAdminPressNew(w http.ResponseWriter, r *http.Request) {
	books, err := s.store.ListAllBooks(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "New press mention", "press")
	data.IsNew = true
	data.Books = books
	data.Press = &adminPressForm{}
	s.renderAdmin(w, "admin_press_form", data)
}

func (s *Server) handleAdminPressCreate(w http.ResponseWriter, r *http.Request) {
	in, form, errMsg := parsePressForm(r)
	if errMsg != "" {
		books, _ := s.store.ListAllBooks(r.Context())
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "New press mention", "press")
		data.IsNew = true
		data.Books = books
		data.Press = &form
		data.Error = errMsg
		s.renderAdmin(w, "admin_press_form", data)
		return
	}
	if err := s.store.AddPressMention(r.Context(), in); err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/press?saved=Press+mention+added.", http.StatusSeeOther)
}

func (s *Server) handleAdminPressEdit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	p, err := s.store.GetPressByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	books, err := s.store.ListAllBooks(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Edit press mention", "press")
	data.PressID = id
	data.Books = books
	data.Press = &adminPressForm{
		Outlet:      p.Outlet,
		Headline:    p.Headline,
		PullQuote:   p.PullQuote,
		URL:         p.URL,
		PublishedOn: p.PublishedOn,
		BookID:      p.BookID,
	}
	s.renderAdmin(w, "admin_press_form", data)
}

func (s *Server) handleAdminPressUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	in, form, errMsg := parsePressForm(r)
	if errMsg != "" {
		books, _ := s.store.ListAllBooks(r.Context())
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "Edit press mention", "press")
		data.PressID = id
		data.Books = books
		data.Press = &form
		data.Error = errMsg
		s.renderAdmin(w, "admin_press_form", data)
		return
	}
	err = s.store.UpdatePressMention(r.Context(), id, in)
	if errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/press?saved=Press+mention+saved.", http.StatusSeeOther)
}

func (s *Server) handleAdminPressDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	if err := s.store.DeletePressMention(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/press?saved=Press+mention+deleted.", http.StatusSeeOther)
}

func parsePressForm(r *http.Request) (store.NewPress, adminPressForm, string) {
	bookID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("book_id")), 10, 64)
	form := adminPressForm{
		Outlet:      r.FormValue("outlet"),
		Headline:    r.FormValue("headline"),
		PullQuote:   r.FormValue("pull_quote"),
		URL:         r.FormValue("url"),
		PublishedOn: r.FormValue("published_on"),
		BookID:      bookID,
	}
	if strings.TrimSpace(form.Outlet) == "" || strings.TrimSpace(form.Headline) == "" {
		return store.NewPress{}, form, "Outlet and headline are required."
	}
	return store.NewPress{
		Outlet:      form.Outlet,
		Headline:    form.Headline,
		PullQuote:   form.PullQuote,
		URL:         form.URL,
		PublishedOn: form.PublishedOn,
		BookID:      form.BookID,
	}, form, ""
}

// --- Pages ---

func (s *Server) handleAdminPages(w http.ResponseWriter, r *http.Request) {
	pages, err := s.store.ListPages(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Pages", "pages")
	data.Pages = pages
	s.renderAdmin(w, "admin_pages", data)
}

func (s *Server) handleAdminPageEdit(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	page, err := s.store.GetPage(r.Context(), slug)
	if errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Edit "+page.Title, "pages")
	data.Page = &page
	s.renderAdmin(w, "admin_page_form", data)
}

func (s *Server) handleAdminPageUpdate(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))
	if title == "" {
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "Edit page", "pages")
		data.Page = &store.Page{Slug: slug, Title: title, Body: body}
		data.Error = "Title is required."
		s.renderAdmin(w, "admin_page_form", data)
		return
	}
	if err := s.store.UpsertPage(r.Context(), slug, title, body); err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/pages/"+slug+"?saved=Page+saved.", http.StatusSeeOther)
}

// --- Tags ---

func (s *Server) handleAdminTags(w http.ResponseWriter, r *http.Request) {
	tags, err := s.store.ListAllTags(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Tags", "tags")
	data.Tags = tags
	s.renderAdmin(w, "admin_tags", data)
}

func (s *Server) handleAdminTagDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	if err := s.store.DeleteTag(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/tags?saved=Tag+deleted.", http.StatusSeeOther)
}

// --- Users (superuser only) ---

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := s.adminBase(r, "Users", "users")
	data.Users = users
	s.renderAdmin(w, "admin_users", data)
}

func (s *Server) handleAdminUserNew(w http.ResponseWriter, r *http.Request) {
	data := s.adminBase(r, "New user", "users")
	s.renderAdmin(w, "admin_user_form", data)
}

func (s *Server) handleAdminUserCreate(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	fullName := r.FormValue("full_name")
	password := r.FormValue("password")
	isSuper := r.FormValue("is_superuser") == "on" || r.FormValue("is_superuser") == "1"

	if _, err := s.store.CreateUser(r.Context(), email, fullName, password, isSuper); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		data := s.adminBase(r, "New user", "users")
		data.UserEmail = email
		data.UserName = fullName
		data.Superuser = isSuper
		data.Error = err.Error()
		s.renderAdmin(w, "admin_user_form", data)
		return
	}
	http.Redirect(w, r, "/admin/users?saved=User+created.", http.StatusSeeOther)
}

func (s *Server) handleAdminUserToggleActive(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.handleNotFound(w, r)
		return
	}
	current, _ := userFromContext(r.Context())
	if current.ID == id {
		http.Redirect(w, r, "/admin/users?saved=Cannot+deactivate+your+own+account.", http.StatusSeeOther)
		return
	}
	active := r.FormValue("active") == "1"
	if err := s.store.SetUserActive(r.Context(), id, active); errors.Is(err, store.ErrNotFound) {
		s.handleNotFound(w, r)
		return
	} else if err != nil {
		s.fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/users?saved=User+updated.", http.StatusSeeOther)
}
