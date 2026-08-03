package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"linjinforum/internal/model"
)

func TestSearchThreadsMatchesTitleBodyRepliesAndLiteralWildcards(t *testing.T) {
	db := newSearchTestDB(t)
	user := model.User{
		Username:     "searcher",
		Email:        "searcher@example.com",
		PasswordHash: "not-used",
		Role:         model.RoleUser,
		Status:       model.UserActive,
	}
	board := model.Board{Name: "General", Slug: "general"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&board).Error; err != nil {
		t.Fatal(err)
	}

	titleMatch := model.Thread{
		BoardID:  board.ID,
		AuthorID: user.ID,
		Title:    "Go database tuning",
		Content:  "A general discussion",
		Status:   model.ThreadNormal,
	}
	bodyMatch := model.Thread{
		BoardID:  board.ID,
		AuthorID: user.ID,
		Title:    "A quiet topic",
		Content:  "PostgreSQL index notes",
		Status:   model.ThreadNormal,
	}
	replyMatch := model.Thread{
		BoardID:  board.ID,
		AuthorID: user.ID,
		Title:    "Another topic",
		Content:  "No keyword in the main body",
		Status:   model.ThreadNormal,
	}
	literalMatch := model.Thread{
		BoardID:  board.ID,
		AuthorID: user.ID,
		Title:    "Reliability notes",
		Content:  "100% reliable in production",
		Status:   model.ThreadNormal,
	}
	for _, thread := range []*model.Thread{&titleMatch, &bodyMatch, &replyMatch, &literalMatch} {
		if err := db.Create(thread).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&model.Post{
		ThreadID: replyMatch.ID,
		AuthorID: user.ID,
		Content:  "The needle is in this reply",
	}).Error; err != nil {
		t.Fatal(err)
	}

	h := NewSearchHandler(db, "sqlite")

	assertThreadSearchIDs(t, h, "database", []uint{titleMatch.ID})
	assertThreadSearchIDs(t, h, "index", []uint{bodyMatch.ID})
	assertThreadSearchIDs(t, h, "needle", []uint{replyMatch.ID})
	assertThreadSearchIDs(t, h, "100%", []uint{literalMatch.ID})
	assertThreadSearchIDs(t, h, "database index", []uint{bodyMatch.ID, titleMatch.ID})
}

func TestSearchPostsMatchesContentKeywords(t *testing.T) {
	db := newSearchTestDB(t)
	post := model.Post{Content: "A useful search keyword"}
	if err := db.Create(&post).Error; err != nil {
		t.Fatal(err)
	}

	h := NewSearchHandler(db, "sqlite")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/search?type=post&q=search", nil)
	h.Search(c)

	if w.Code != http.StatusOK {
		t.Fatalf("search posts status = %d, body = %s", w.Code, w.Body.String())
	}
	var response struct {
		Data struct {
			Items []model.Post `json:"items"`
			Total int64        `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Data.Total != 1 || len(response.Data.Items) != 1 || response.Data.Items[0].ID != post.ID {
		t.Fatalf("unexpected post search response: %+v", response.Data)
	}
}

func newSearchTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Board{}, &model.Thread{}, &model.Post{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func assertThreadSearchIDs(t *testing.T, h *SearchHandler, query string, want []uint) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/search?q="+url.QueryEscape(query), nil)
	h.Search(c)

	if w.Code != http.StatusOK {
		t.Fatalf("search %q status = %d, body = %s", query, w.Code, w.Body.String())
	}
	var response struct {
		Data struct {
			Items []model.Thread `json:"items"`
			Total int64          `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Data.Total != int64(len(want)) || len(response.Data.Items) != len(want) {
		t.Fatalf("search %q returned %d items, want %d: %s", query, response.Data.Total, len(want), w.Body.String())
	}
	for i, id := range want {
		if response.Data.Items[i].ID != id {
			t.Fatalf("search %q item %d = %d, want %d", query, i, response.Data.Items[i].ID, id)
		}
	}
}
