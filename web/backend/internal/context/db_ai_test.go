package context

import (
	"backend/model"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

// contract tests of the AI data: tokens, revisions, AI marks. They run for
// every implementation through TestDbContract.

var tokenSeq int

func newTokenRec(userID, name string) *ApiTokenRecord {
	tokenSeq++
	return &ApiTokenRecord{
		ID:        fmt.Sprintf("token-%04d", tokenSeq),
		UserID:    userID,
		Name:      name,
		Prefix:    "artm_abcd",
		TokenHash: fmt.Sprintf("%064d", tokenSeq),
		NovelIDs:  []string{},
		CreatedAt: novelBase.Add(time.Duration(tokenSeq) * time.Second),
	}
}

func mustCreateToken(t *testing.T, db DbIf, tok *ApiTokenRecord) *ApiTokenRecord {
	t.Helper()
	if err := db.CreateApiToken(tok); err != nil {
		t.Fatalf("create token %s: %v", tok.Name, err)
	}
	return tok
}

var revBase = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

func newRev(novelID string, target model.RevisionTarget, targetID string, action model.RevisionAction, actor model.RevisionActorKind, at time.Time) *RevisionRecord {
	return &RevisionRecord{
		ID:        fmt.Sprintf("rev-%d", at.UnixNano()),
		NovelID:   novelID,
		Target:    target,
		TargetID:  targetID,
		Action:    action,
		ActorKind: actor,
		Summary:   "s",
		Before:    json.RawMessage(`{"v":1}`),
		After:     json.RawMessage(`{"v":2}`),
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func mustAddRev(t *testing.T, db DbIf, r *RevisionRecord, mergeSince time.Time) *RevisionRecord {
	t.Helper()
	stored, err := db.AddRevision(r, mergeSince)
	if err != nil {
		t.Fatalf("add revision: %v", err)
	}
	return stored
}

func revSeqs(revs []*RevisionRecord) []int64 {
	seqs := make([]int64, len(revs))
	for i, r := range revs {
		seqs[i] = r.Seq
	}
	return seqs
}

func mark(target AIPendingTarget, id string) AIPendingItem {
	return AIPendingItem{Target: target, TargetID: id}
}

func mustMarks(t *testing.T, db DbIf, novelID string) []AIPendingItem {
	t.Helper()
	items, err := db.ListAIPending(novelID)
	if err != nil {
		t.Fatalf("list marks: %v", err)
	}
	return items
}

var aiContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"api token create, get by hash, list order, touch, delete", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		if list, err := db.ListApiTokens(a.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty: %v %v", list, err)
		}
		t2 := newTokenRec(a.ID, "second")
		t1 := newTokenRec(a.ID, "first")
		t1.CreatedAt = t2.CreatedAt.Add(-time.Hour)
		exp := revBase.Add(time.Hour)
		t1.ExpiresAt = &exp
		t1.NovelIDs = []string{"n1", "n2"}
		mustCreateToken(t, db, t2)
		mustCreateToken(t, db, t1)
		other := mustCreateToken(t, db, newTokenRec(b.ID, "bob's"))

		got, err := db.GetApiTokenByHash(t1.TokenHash)
		if err != nil || !reflect.DeepEqual(got, t1) {
			t.Fatalf("by hash: %+v %v", got, err)
		}
		if _, err := db.GetApiTokenByHash("nope"); !errors.Is(err, ErrApiTokenNotFound) {
			t.Fatalf("missing hash: %v", err)
		}
		if list, _ := db.ListApiTokens(a.ID); !reflect.DeepEqual(list, []*ApiTokenRecord{t1, t2}) {
			t.Fatalf("list: %+v", list)
		}

		at := revBase.Add(2 * time.Hour)
		if err := db.TouchApiToken(a.ID, t1.ID, at); err != nil {
			t.Fatal(err)
		}
		if got, _ := db.GetApiTokenByHash(t1.TokenHash); got.LastUsedAt == nil || !got.LastUsedAt.Equal(at) {
			t.Fatalf("touch: %+v", got)
		}
		if err := db.TouchApiToken(b.ID, t1.ID, at); !errors.Is(err, ErrApiTokenNotFound) {
			t.Fatalf("touch other user's: %v", err)
		}

		// another user's token is not found, and stays
		if err := db.DeleteApiToken(a.ID, other.ID); !errors.Is(err, ErrApiTokenNotFound) {
			t.Fatalf("delete other's: %v", err)
		}
		if err := db.DeleteApiToken(a.ID, t1.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.GetApiTokenByHash(t1.TokenHash); !errors.Is(err, ErrApiTokenNotFound) {
			t.Fatalf("deleted token still found by hash: %v", err)
		}
		if err := db.DeleteApiToken(a.ID, t1.ID); !errors.Is(err, ErrApiTokenNotFound) {
			t.Fatalf("delete twice: %v", err)
		}
		if _, err := db.GetApiTokenByHash(other.TokenHash); err != nil {
			t.Fatalf("bob's token: %v", err)
		}
	}},
	{"api token: unknown user, unique hash, limit per user", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		if err := db.CreateApiToken(newTokenRec("ghost", "x")); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		first := mustCreateToken(t, db, newTokenRec(a.ID, "x"))
		dup := newTokenRec(b.ID, "y")
		dup.TokenHash = first.TokenHash
		if err := db.CreateApiToken(dup); !errors.Is(err, ErrApiTokenHashTaken) {
			t.Fatalf("hash taken: %v", err)
		}
		for i := 1; i < MaxApiTokensPerUser; i++ {
			mustCreateToken(t, db, newTokenRec(a.ID, "x"))
		}
		if err := db.CreateApiToken(newTokenRec(a.ID, "x")); !errors.Is(err, ErrTooManyApiTokens) {
			t.Fatalf("limit: %v", err)
		}
		// other users are not affected; deleting frees a slot
		mustCreateToken(t, db, newTokenRec(b.ID, "y"))
		if err := db.DeleteApiToken(a.ID, first.ID); err != nil {
			t.Fatal(err)
		}
		mustCreateToken(t, db, newTokenRec(a.ID, "x"))
	}},
	{"api token limit holds under concurrent creates", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		var wg sync.WaitGroup
		recs := make([]*ApiTokenRecord, MaxApiTokensPerUser+5)
		for i := range recs {
			recs[i] = newTokenRec(a.ID, "x")
		}
		for _, r := range recs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = db.CreateApiToken(r)
			}()
		}
		wg.Wait()
		if list, _ := db.ListApiTokens(a.ID); len(list) != MaxApiTokensPerUser {
			t.Fatalf("got %d tokens", len(list))
		}
	}},
	{"revisions: seq per novel, get, list filters and paging", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		if _, err := db.AddRevision(newRev("ghost", model.RevisionTargetNovel, "ghost", model.RevisionActionUpdate, model.RevisionActorAuthor, revBase), time.Time{}); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		if items, latest, more, err := db.ListRevisions(n.ID, RevisionQuery{}); err != nil || items == nil || len(items) != 0 || latest != 0 || more {
			t.Fatalf("empty: %v %d %v %v", items, latest, more, err)
		}
		var added []*RevisionRecord
		for i := range 6 {
			actor := model.RevisionActorAuthor
			r := newRev(n.ID, model.RevisionTargetNote, fmt.Sprintf("note-%d", i), model.RevisionActionCreate, actor, revBase.Add(time.Duration(i)*time.Minute))
			if i%2 == 1 {
				r.ActorKind, r.TokenID, r.TokenName, r.SessionID = model.RevisionActorAI, "tok", "Claude", "sess"
			}
			r.Seq = 99 // ignored
			added = append(added, mustAddRev(t, db, r, time.Time{}))
		}
		if seqs := revSeqs(added); !reflect.DeepEqual(seqs, []int64{1, 2, 3, 4, 5, 6}) {
			t.Fatalf("seqs: %v", seqs)
		}
		// another novel has its own sequence
		if r := mustAddRev(t, db, newRev(other.ID, model.RevisionTargetNovel, other.ID, model.RevisionActionUpdate, model.RevisionActorAuthor, revBase), time.Time{}); r.Seq != 1 {
			t.Fatalf("other novel seq %d", r.Seq)
		}

		got, err := db.GetRevision(n.ID, added[2].ID)
		if err != nil || !reflect.DeepEqual(got, added[2]) {
			t.Fatalf("get: %+v %v", got, err)
		}
		if _, err := db.GetRevision(other.ID, added[2].ID); !errors.Is(err, ErrRevisionNotFound) {
			t.Fatalf("revision of another novel: %v", err)
		}
		if _, err := db.GetRevision("ghost", added[2].ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}

		cases := []struct {
			name string
			q    RevisionQuery
			want []int64
			more bool
		}{
			{"all", RevisionQuery{}, []int64{6, 5, 4, 3, 2, 1}, false},
			{"limit", RevisionQuery{Limit: 2}, []int64{6, 5}, true},
			{"limit exact", RevisionQuery{Limit: 6}, []int64{6, 5, 4, 3, 2, 1}, false},
			{"after", RevisionQuery{AfterSeq: 4}, []int64{6, 5}, false},
			{"before", RevisionQuery{BeforeSeq: 3, Limit: 1}, []int64{2}, true},
			{"after and before", RevisionQuery{AfterSeq: 2, BeforeSeq: 5}, []int64{4, 3}, false},
			{"ai", RevisionQuery{ActorKind: model.RevisionActorAI}, []int64{6, 4, 2}, false},
			{"author limited", RevisionQuery{ActorKind: model.RevisionActorAuthor, Limit: 2}, []int64{5, 3}, true},
			{"session", RevisionQuery{SessionID: "sess", AfterSeq: 3}, []int64{6, 4}, false},
			{"no match", RevisionQuery{SessionID: "nope"}, []int64{}, false},
		}
		for _, tc := range cases {
			items, latest, more, err := db.ListRevisions(n.ID, tc.q)
			if err != nil || latest != 6 || more != tc.more || !reflect.DeepEqual(revSeqs(items), tc.want) {
				t.Fatalf("%s: %v latest %d more %v err %v", tc.name, revSeqs(items), latest, more, err)
			}
		}
		if _, _, _, err := db.ListRevisions("ghost", RevisionQuery{}); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
	}},
	{"revisions: merge rule", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		at := revBase
		step := func() time.Time { at = at.Add(time.Minute); return at }
		upd := func(targetID string, actor model.RevisionActorKind) *RevisionRecord {
			now := step()
			return newRev(n.ID, model.RevisionTargetNote, targetID, model.RevisionActionUpdate, actor, now)
		}

		first := mustAddRev(t, db, upd("x", model.RevisionActorAuthor), time.Time{})
		// same item, same actor, both update, within the window: merged
		second := upd("x", model.RevisionActorAuthor)
		second.After, second.Summary = json.RawMessage(`{"v":3}`), "merged"
		merged := mustAddRev(t, db, second, first.UpdatedAt)
		if merged.ID != first.ID || merged.Seq != first.Seq || string(merged.Before) != string(first.Before) ||
			!merged.CreatedAt.Equal(first.CreatedAt) || string(merged.After) != `{"v":3}` || merged.Summary != "merged" ||
			!merged.UpdatedAt.Equal(second.UpdatedAt) {
			t.Fatalf("merge: %+v", merged)
		}
		if items, _, _, _ := db.ListRevisions(n.ID, RevisionQuery{}); len(items) != 1 || !reflect.DeepEqual(items[0], merged) {
			t.Fatalf("after merge: %+v", items)
		}

		latest := merged
		notMerged := []struct {
			name       string
			r          *RevisionRecord
			mergeSince func() time.Time
		}{
			{"zero mergeSince", upd("x", model.RevisionActorAuthor), func() time.Time { return time.Time{} }},
			{"latest older than mergeSince", upd("x", model.RevisionActorAuthor), func() time.Time { return at.Add(time.Second) }},
			{"other item", upd("y", model.RevisionActorAuthor), func() time.Time { return revBase }},
			{"other actor", upd("y", model.RevisionActorAI), func() time.Time { return revBase }},
		}
		for _, tc := range notMerged {
			since := tc.mergeSince()
			got := mustAddRev(t, db, tc.r, since)
			if got.Seq != latest.Seq+1 || got.ID != tc.r.ID {
				t.Fatalf("%s: merged into %+v", tc.name, got)
			}
			latest = got
		}
		// other token
		r := upd("y", model.RevisionActorAI)
		r.TokenID = "other"
		if got := mustAddRev(t, db, r, revBase); got.Seq != latest.Seq+1 {
			t.Fatalf("other token merged")
		} else {
			latest = got
		}
		// a non-update action never merges, in either position
		del := newRev(n.ID, model.RevisionTargetNote, "y", model.RevisionActionDelete, model.RevisionActorAI, step())
		del.TokenID = "other"
		if got := mustAddRev(t, db, del, revBase); got.Seq != latest.Seq+1 {
			t.Fatalf("delete merged")
		} else {
			latest = got
		}
		r = upd("y", model.RevisionActorAI)
		r.TokenID = "other"
		if got := mustAddRev(t, db, r, revBase); got.Seq != latest.Seq+1 {
			t.Fatalf("update merged into a delete")
		} else {
			latest = got
		}
		// merging only looks at the latest revision of the novel
		mustAddRev(t, db, upd("z", model.RevisionActorAuthor), time.Time{})
		if got := mustAddRev(t, db, upd("x", model.RevisionActorAuthor), revBase); got.Seq != latest.Seq+2 {
			t.Fatalf("merged into an older revision: %+v", got)
		}
	}},
	{"revisions: pruned to the limit, seq never reused", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		total := MaxRevisionsPerNovel + 3
		for i := range total {
			r := newRev(n.ID, model.RevisionTargetNovel, n.ID, model.RevisionActionUpdate, model.RevisionActorAuthor, revBase.Add(time.Duration(i)*time.Second))
			mustAddRev(t, db, r, time.Time{})
		}
		items, latest, more, err := db.ListRevisions(n.ID, RevisionQuery{})
		if err != nil || len(items) != MaxRevisionsPerNovel || latest != int64(total) || more {
			t.Fatalf("after prune: %d items, latest %d, more %v, %v", len(items), latest, more, err)
		}
		if oldest := items[len(items)-1].Seq; oldest != int64(total-MaxRevisionsPerNovel+1) {
			t.Fatalf("oldest kept seq %d", oldest)
		}
		next := mustAddRev(t, db, newRev(n.ID, model.RevisionTargetNovel, n.ID, model.RevisionActionCreate, model.RevisionActorAuthor, revBase.Add(time.Hour)), time.Time{})
		if next.Seq != int64(total+1) {
			t.Fatalf("next seq %d", next.Seq)
		}
	}},
	{"ai marks: set, list, clear", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		if items := mustMarks(t, db, n.ID); items == nil || len(items) != 0 {
			t.Fatalf("empty: %v", items)
		}
		set := []AIPendingItem{mark(AIPendingOutlineNode, "b"), mark(AIPendingNote, "x"), mark(AIPendingOutlineNode, "a"), mark(AIPendingNovel, n.ID)}
		if err := db.SetAIPending(n.ID, set, true); err != nil {
			t.Fatal(err)
		}
		// setting twice is fine
		if err := db.SetAIPending(n.ID, set[:1], true); err != nil {
			t.Fatal(err)
		}
		if err := db.SetAIPending(other.ID, []AIPendingItem{mark(AIPendingNote, "x")}, true); err != nil {
			t.Fatal(err)
		}
		want := []AIPendingItem{mark(AIPendingNote, "x"), mark(AIPendingNovel, n.ID), mark(AIPendingOutlineNode, "a"), mark(AIPendingOutlineNode, "b")}
		if got := mustMarks(t, db, n.ID); !reflect.DeepEqual(got, want) {
			t.Fatalf("list: %v", got)
		}
		// removing, also one that is not there
		if err := db.SetAIPending(n.ID, []AIPendingItem{mark(AIPendingOutlineNode, "a"), mark(AIPendingCharacter, "nope")}, false); err != nil {
			t.Fatal(err)
		}
		if got := mustMarks(t, db, n.ID); !reflect.DeepEqual(got, []AIPendingItem{want[0], want[1], want[3]}) {
			t.Fatalf("after remove: %v", got)
		}
		if err := db.ClearAIPending(n.ID); err != nil {
			t.Fatal(err)
		}
		if got := mustMarks(t, db, n.ID); len(got) != 0 {
			t.Fatalf("after clear: %v", got)
		}
		if got := mustMarks(t, db, other.ID); len(got) != 1 {
			t.Fatalf("other novel lost its mark: %v", got)
		}
		if err := db.SetAIPending("ghost", set, true); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("set missing novel: %v", err)
		}
		if _, err := db.ListAIPending("ghost"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("list missing novel: %v", err)
		}
		if err := db.ClearAIPending("ghost"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("clear missing novel: %v", err)
		}
	}},
	{"ai marks: deletes and outline saves drop the marks of what is gone; marks never bump versions", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		note := mustCreateNote(t, db, newNoteRec(n.ID, "t"))
		keep := mustCreateNote(t, db, newNoteRec(n.ID, "keep"))
		hero := mustCreateChar(t, db, newCharRec(n.ID, "hero"))
		villain := mustCreateChar(t, db, newCharRec(n.ID, "villain"))
		now := novelBase.Add(time.Hour)
		if _, err := db.PutOutline(n.ID, 0, []model.OutlineNode{eventNode("e", hero.ID), charNode("h", hero.ID), charNode("v", villain.ID), worldNode("w")}, nil, now); err != nil {
			t.Fatal(err)
		}
		all := []AIPendingItem{
			mark(AIPendingNote, note.ID), mark(AIPendingNote, keep.ID),
			mark(AIPendingCharacter, hero.ID), mark(AIPendingCharacter, villain.ID),
			mark(AIPendingOutlineNode, "e"), mark(AIPendingOutlineNode, "h"), mark(AIPendingOutlineNode, "v"), mark(AIPendingOutlineNode, "w"),
		}
		novelBefore := mustGetNovel(t, db, n.ID)
		if err := db.SetAIPending(n.ID, all, true); err != nil {
			t.Fatal(err)
		}
		if got, _ := db.GetNote(n.ID, note.ID); got.Version != 1 {
			t.Fatalf("mark bumped the note: %+v", got)
		}
		if o := mustGetOutline(t, db, n.ID); o.Version != 1 {
			t.Fatalf("mark bumped the outline: %+v", o)
		}
		if after := mustGetNovel(t, db, n.ID); !after.UpdatedAt.Equal(novelBefore.UpdatedAt) {
			t.Fatalf("mark bumped the novel")
		}

		if err := db.DeleteNote(n.ID, note.ID, now); err != nil {
			t.Fatal(err)
		}
		// deleting hero removes its node h (and its mark), not the event node
		if err := db.DeleteCharacter(n.ID, hero.ID, now); err != nil {
			t.Fatal(err)
		}
		want := []AIPendingItem{
			mark(AIPendingCharacter, villain.ID), mark(AIPendingNote, keep.ID),
			mark(AIPendingOutlineNode, "e"), mark(AIPendingOutlineNode, "v"), mark(AIPendingOutlineNode, "w"),
		}
		if got := mustMarks(t, db, n.ID); !reflect.DeepEqual(got, want) {
			t.Fatalf("after deletes: %v", got)
		}
		// an outline save drops the marks of removed nodes only
		o := mustGetOutline(t, db, n.ID)
		if _, err := db.PutOutline(n.ID, o.Version, []model.OutlineNode{eventNode("e"), worldNode("new")}, nil, now); err != nil {
			t.Fatal(err)
		}
		want = []AIPendingItem{mark(AIPendingCharacter, villain.ID), mark(AIPendingNote, keep.ID), mark(AIPendingOutlineNode, "e")}
		if got := mustMarks(t, db, n.ID); !reflect.DeepEqual(got, want) {
			t.Fatalf("after outline save: %v", got)
		}
		// a failed save changes nothing
		if _, err := db.PutOutline(n.ID, 0, nil, nil, now); !errors.Is(err, ErrOutlineConflict) {
			t.Fatalf("conflict: %v", err)
		}
		if got := mustMarks(t, db, n.ID); !reflect.DeepEqual(got, want) {
			t.Fatalf("after failed save: %v", got)
		}
	}},
	{"delete novel removes its revisions, seq counter and ai marks", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		for _, id := range []string{n.ID, other.ID} {
			for i := range 3 {
				mustAddRev(t, db, newRev(id, model.RevisionTargetNovel, id, model.RevisionActionUpdate, model.RevisionActorAuthor, revBase.Add(time.Duration(i)*time.Second)), time.Time{})
			}
			if err := db.SetAIPending(id, []AIPendingItem{mark(AIPendingNovel, id)}, true); err != nil {
				t.Fatal(err)
			}
		}
		if err := db.DeleteNovel(n.ID); err != nil {
			t.Fatal(err)
		}
		snap, _ := db.Snapshot()
		for _, r := range snap.Revisions {
			if r.NovelID == n.ID {
				t.Fatalf("revision left: %+v", r)
			}
		}
		if len(snap.Revisions) != 3 || len(snap.AIPending) != 1 || snap.AIPending[0].NovelID != other.ID {
			t.Fatalf("left over: %+v %+v", snap.Revisions, snap.AIPending)
		}
		// a novel created again with the same id starts from seq 1
		again := *n
		mustCreateNovel(t, db, &again)
		if r := mustAddRev(t, db, newRev(n.ID, model.RevisionTargetNovel, n.ID, model.RevisionActionCreate, model.RevisionActorAuthor, revBase), time.Time{}); r.Seq != 1 {
			t.Fatalf("seq %d", r.Seq)
		}
		if got := mustMarks(t, db, n.ID); len(got) != 0 {
			t.Fatalf("marks came back: %v", got)
		}
	}},
	{"snapshot includes ai data; restore replaces it and rebuilds seq counters", func(t *testing.T, db DbIf) {
		empty, err := db.Snapshot()
		if err != nil || empty.ApiTokens == nil || empty.Revisions == nil || empty.AIPending == nil {
			t.Fatalf("empty snapshot: %+v, %v", empty, err)
		}
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		nb := newNovelRec(a.ID, "b")
		na := newNovelRec(a.ID, "a")
		na.ID, nb.ID = "novel-a", "novel-b"
		mustCreateNovel(t, db, nb)
		mustCreateNovel(t, db, na)
		tb := mustCreateToken(t, db, newTokenRec(b.ID, "b"))
		ta2 := mustCreateToken(t, db, newTokenRec(a.ID, "a2"))
		ta1 := newTokenRec(a.ID, "a1")
		ta1.CreatedAt = ta2.CreatedAt.Add(-time.Hour)
		mustCreateToken(t, db, ta1)
		rb1 := mustAddRev(t, db, newRev(nb.ID, model.RevisionTargetNovel, nb.ID, model.RevisionActionCreate, model.RevisionActorAuthor, revBase), time.Time{})
		ra1 := mustAddRev(t, db, newRev(na.ID, model.RevisionTargetNote, "x", model.RevisionActionCreate, model.RevisionActorAI, revBase.Add(time.Second)), time.Time{})
		ra1Del := newRev(na.ID, model.RevisionTargetNote, "x", model.RevisionActionDelete, model.RevisionActorAuthor, revBase.Add(2*time.Second))
		ra1Del.After = nil
		ra2 := mustAddRev(t, db, ra1Del, time.Time{})
		if err := db.SetAIPending(nb.ID, []AIPendingItem{mark(AIPendingNovel, nb.ID)}, true); err != nil {
			t.Fatal(err)
		}
		if err := db.SetAIPending(na.ID, []AIPendingItem{mark(AIPendingOutlineNode, "z"), mark(AIPendingNote, "x")}, true); err != nil {
			t.Fatal(err)
		}

		snap, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		wantTokens := []*ApiTokenRecord{ta1, ta2, tb}
		if a.ID > b.ID {
			wantTokens = []*ApiTokenRecord{tb, ta1, ta2}
		}
		if !reflect.DeepEqual(snap.ApiTokens, wantTokens) {
			t.Fatalf("tokens: %+v", snap.ApiTokens)
		}
		if !reflect.DeepEqual(snap.Revisions, []*RevisionRecord{ra1, ra2, rb1}) {
			t.Fatalf("revisions: %+v", snap.Revisions)
		}
		wantMarks := []*AIPendingRecord{
			{NovelID: na.ID, Target: AIPendingNote, TargetID: "x"},
			{NovelID: na.ID, Target: AIPendingOutlineNode, TargetID: "z"},
			{NovelID: nb.ID, Target: AIPendingNovel, TargetID: nb.ID},
		}
		if !reflect.DeepEqual(snap.AIPending, wantMarks) {
			t.Fatalf("marks: %+v", snap.AIPending)
		}

		for name, open := range dbFactories {
			fresh := open(t)
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, _ := fresh.Snapshot()
			if !reflect.DeepEqual(again, snap) {
				t.Fatalf("%s: round trip:\n got %+v\nwant %+v", name, again, snap)
			}
			if got, err := fresh.GetApiTokenByHash(ta1.TokenHash); err != nil || got.ID != ta1.ID {
				t.Fatalf("%s: hash index not rebuilt: %v", name, err)
			}
			// the seq counter continues from the highest restored seq
			if r := mustAddRev(t, fresh, newRev(na.ID, model.RevisionTargetNovel, na.ID, model.RevisionActionUpdate, model.RevisionActorAuthor, revBase.Add(time.Hour)), time.Time{}); r.Seq != 3 {
				t.Fatalf("%s: next seq %d", name, r.Seq)
			}
			// the token limit counts restored tokens
			for i := 2; i < MaxApiTokensPerUser; i++ {
				mustCreateToken(t, fresh, newTokenRec(a.ID, "x"))
			}
			if err := fresh.CreateApiToken(newTokenRec(a.ID, "x")); !errors.Is(err, ErrTooManyApiTokens) {
				t.Fatalf("%s: limit after restore: %v", name, err)
			}
			_ = fresh.Release()
		}

		// nil means none
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels}); err != nil {
			t.Fatal(err)
		}
		after, _ := db.Snapshot()
		if len(after.ApiTokens)+len(after.Revisions)+len(after.AIPending) != 0 {
			t.Fatalf("left over: %+v", after)
		}
		if _, err := db.GetApiTokenByHash(ta1.TokenHash); !errors.Is(err, ErrApiTokenNotFound) {
			t.Fatalf("hash index left over: %v", err)
		}
		if r := mustAddRev(t, db, newRev(na.ID, model.RevisionTargetNovel, na.ID, model.RevisionActionUpdate, model.RevisionActorAuthor, revBase), time.Time{}); r.Seq != 1 {
			t.Fatalf("seq counter left over: %d", r.Seq)
		}
	}},
	{"restore with bad ai data fails and changes nothing", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		tok := mustCreateToken(t, db, newTokenRec(a.ID, "t"))
		rev := mustAddRev(t, db, newRev(n.ID, model.RevisionTargetNovel, n.ID, model.RevisionActionCreate, model.RevisionActorAuthor, revBase), time.Time{})
		if err := db.SetAIPending(n.ID, []AIPendingItem{mark(AIPendingNovel, n.ID)}, true); err != nil {
			t.Fatal(err)
		}
		before, _ := db.Snapshot()

		orphanTok := newTokenRec("ghost", "o")
		dupTok := *tok
		dupTok.TokenHash = "other"
		sameHash := newTokenRec(a.ID, "h")
		sameHash.TokenHash = tok.TokenHash
		orphanRev := *rev
		orphanRev.NovelID = "ghost"
		dupRevID := *rev
		dupRevID.Seq = 7
		dupRevSeq := *rev
		dupRevSeq.ID = "other"
		mk := &AIPendingRecord{NovelID: n.ID, Target: AIPendingNovel, TargetID: n.ID}
		orphanMark := &AIPendingRecord{NovelID: "ghost", Target: AIPendingNote, TargetID: "x"}
		cases := []struct {
			name   string
			tokens []*ApiTokenRecord
			revs   []*RevisionRecord
			marks  []*AIPendingRecord
			want   error
		}{
			{"token of a missing user", []*ApiTokenRecord{orphanTok}, nil, nil, ErrOrphanApiToken},
			{"duplicate token id", []*ApiTokenRecord{tok, &dupTok}, nil, nil, ErrDuplicateApiToken},
			{"duplicate token hash", []*ApiTokenRecord{tok, sameHash}, nil, nil, ErrApiTokenHashTaken},
			{"revision of a missing novel", nil, []*RevisionRecord{&orphanRev}, nil, ErrOrphanRevision},
			{"duplicate revision id", nil, []*RevisionRecord{rev, &dupRevID}, nil, ErrDuplicateRevision},
			{"duplicate revision seq", nil, []*RevisionRecord{rev, &dupRevSeq}, nil, ErrDuplicateRevision},
			{"mark of a missing novel", nil, nil, []*AIPendingRecord{orphanMark}, ErrOrphanAIPending},
			{"duplicate mark", nil, nil, []*AIPendingRecord{mk, mk}, ErrDuplicateAIPending},
		}
		for _, tc := range cases {
			err := db.Restore(&Snapshot{Users: before.Users, Novels: before.Novels, ApiTokens: tc.tokens, Revisions: tc.revs, AIPending: tc.marks})
			if !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, err, tc.want)
			}
		}
		for _, s := range []*Snapshot{
			{Users: before.Users, ApiTokens: []*ApiTokenRecord{nil}},
			{Users: before.Users, Novels: before.Novels, Revisions: []*RevisionRecord{nil}},
			{Users: before.Users, Novels: before.Novels, AIPending: []*AIPendingRecord{nil}},
		} {
			if err := db.Restore(s); err == nil {
				t.Fatal("nil record accepted")
			}
		}
		if after, _ := db.Snapshot(); !reflect.DeepEqual(after, before) {
			t.Fatalf("data changed:\nbefore %+v\n after %+v", before, after)
		}
	}},
}
