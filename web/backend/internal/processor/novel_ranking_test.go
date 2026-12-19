package processor

import (
	"backend/internal/context"
	"backend/model"
	"testing"
	"time"
)

func TestNovelRankingReaders(t *testing.T) {
	p := newTestProcessor(t)
	base := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	author := mustRegister(t, p, "nr_author", "password")
	if _, errDetail := p.SaveMyAuthorProfile(author.ID, &model.RequestAuthorProfile{PenName: "月下"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	other := mustRegister(t, p, "nr_other", "password")
	novel := func(id, title string, authorID string, listedAt time.Time) {
		t.Helper()
		if err := p.CreateNovel(&context.NovelRecord{ID: id, AuthorID: authorID, Title: title, ListedAt: listedAt, CreatedAt: base, UpdatedAt: base}); err != nil {
			t.Fatal(err)
		}
	}
	novel("n-a", "甲", author.ID, base.Add(2*time.Hour))
	novel("n-b", "乙", author.ID, base.Add(time.Hour))
	novel("n-c", "丙", author.ID, base)
	novel("n-zero", "零", author.ID, base)
	novel("n-hidden", "未上架", author.ID, time.Time{})
	novel("n-off", "停用", other.ID, base)
	readers := make([]*model.User, 4)
	for i := range readers {
		readers[i] = mustRegister(t, p, "nr_reader_"+string(rune('a'+i)), "password")
	}
	read := func(u *model.User, novelID string) {
		t.Helper()
		if _, err := p.RecordChapterRead(context.ChapterRead{UserID: u.ID, NovelID: novelID, ChapterID: "c1", At: base, Date: "2026-06-01"}); err != nil {
			t.Fatal(err)
		}
	}
	// n-c: 3 readers; n-a and n-b: 2 each (n-b listed first); n-hidden
	// and n-off have readers but are not visible
	for _, u := range readers[:3] {
		read(u, "n-c")
	}
	read(readers[0], "n-a")
	read(readers[1], "n-a")
	read(readers[2], "n-b")
	read(readers[3], "n-b")
	read(readers[3], "n-b")
	read(readers[0], "n-hidden")
	read(readers[0], "n-off")
	admin, err := p.GetUserByUsername(testAdminName)
	if err != nil {
		t.Fatal(err)
	}
	if _, errDetail := p.AdminSetUserStatus(admin.ID, other.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}

	page, errDetail := p.GetNovelRanking(model.NovelRankingBoardReaders, RankingQuery{Page: 1, PageSize: 50})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	type row struct {
		rank    int
		id      string
		readers int
	}
	want := []row{{1, "n-c", 3}, {2, "n-b", 2}, {2, "n-a", 2}}
	if len(page.Items) != len(want) || page.Total != len(want) {
		t.Fatalf("got %+v", page.Items)
	}
	for i, w := range want {
		it := page.Items[i]
		if (row{it.Rank, it.NovelID, it.ReaderCount}) != w {
			t.Errorf("row %d: got %+v, want %+v", i, it, w)
		}
		if it.AuthorName != "月下" {
			t.Errorf("row %d: author name %q", i, it.AuthorName)
		}
	}

	page, errDetail = p.GetNovelRanking(model.NovelRankingBoardReaders, RankingQuery{Page: 2, PageSize: 2})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	if len(page.Items) != 1 || page.Items[0].NovelID != "n-a" || page.Items[0].Rank != 2 {
		t.Fatalf("page 2: %+v", page.Items)
	}

	if b, errDetail := ParseNovelRankingBoard(""); errDetail != nil || b != model.NovelRankingBoardReaders {
		t.Errorf("default board: %v %v", b, errDetail)
	}
	if _, errDetail := ParseNovelRankingBoard("words"); errDetail == nil || errDetail.HttpStatus != 400 {
		t.Errorf("unknown board: %v", errDetail)
	}
}
