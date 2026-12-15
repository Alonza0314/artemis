// Novel cover tests: one image per novel, uploaded as multipart. They belong
// to the `novel` area, so scripts/novel.sh runs them too.
package integrationtest

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"mime/multipart"
	"net/http"
	"testing"
)

func coverPath(novelID string) string { return "/api/me/novels/" + novelID + "/cover" }

func pngImage(t *testing.T, w, h int, noisy bool) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	r := rand.New(rand.NewSource(1))
	for y := range h {
		for x := range w {
			c := color.NRGBA{R: 27, G: 163, B: 150, A: 255}
			if noisy {
				c = color.NRGBA{R: uint8(r.Intn(256)), G: uint8(r.Intn(256)), B: uint8(r.Intn(256)), A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegImage(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Upload sends POST; covers are PUT, so send the multipart body by hand.
func putMultipart(t *testing.T, path, token, filename string, data []byte) *Response {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = w.Close()
	return send(t, http.MethodPut, path, token, map[string]string{"Content-Type": w.FormDataContentType()}, buf.Bytes())
}

func TestNovelCoverUploadReplaceRemove(t *testing.T) {
	author := newAuthor(t, "coverartist")
	nv := createNovel(t, author.Token, "with a cover")
	if nv.HasCover || nv.CoverUpdatedAt != "" {
		t.Fatalf("new novel %+v has a cover", nv)
	}
	Expect(t, Do(t, http.MethodGet, coverPath(nv.ID), author.Token, nil), http.StatusNotFound, "COVER_NOT_FOUND")

	img := pngImage(t, 400, 600, false)
	r := putMultipart(t, coverPath(nv.ID), author.Token, "cover.png", img)
	Expect(t, r, http.StatusOK, "")
	var got novel
	r.JSON(t, &got)
	if !got.HasCover || got.CoverUpdatedAt == "" {
		t.Fatalf("after upload %+v", got)
	}
	r = Do(t, http.MethodGet, coverPath(nv.ID), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	if r.Header.Get("Content-Type") != "image/png" || !bytes.Equal(r.Body, img) {
		t.Fatalf("cover %s, %d bytes", r.Header.Get("Content-Type"), len(r.Body))
	}

	// a JPEG named .png replaces it; the type comes from the content
	jpg := jpegImage(t, 300, 450)
	r = putMultipart(t, coverPath(nv.ID), author.Token, "looks-like.png", jpg)
	Expect(t, r, http.StatusOK, "")
	var replaced novel
	r.JSON(t, &replaced)
	if replaced.CoverUpdatedAt == got.CoverUpdatedAt {
		t.Fatal("coverUpdatedAt did not change on replace")
	}
	r = Do(t, http.MethodGet, coverPath(nv.ID), author.Token, nil)
	if r.Header.Get("Content-Type") != "image/jpeg" || !bytes.Equal(r.Body, jpg) {
		t.Fatalf("replaced cover %s", r.Header.Get("Content-Type"))
	}
	if list := getNovel(t, author.Token, nv.ID); !list.HasCover {
		t.Fatal("GET novel lost hasCover")
	}

	Expect(t, Do(t, http.MethodDelete, coverPath(nv.ID), author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, coverPath(nv.ID), author.Token, nil), http.StatusNotFound, "COVER_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, coverPath(nv.ID), author.Token, nil), http.StatusNotFound, "COVER_NOT_FOUND")
	if after := getNovel(t, author.Token, nv.ID); after.HasCover || after.CoverUpdatedAt != "" {
		t.Fatalf("after delete %+v", after)
	}
}

func TestNovelCoverValidation(t *testing.T) {
	author := newAuthor(t, "coverval")
	nv := createNovel(t, author.Token, "validation")

	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "fake.png", []byte("this is not an image at all")), http.StatusBadRequest, "INVALID_COVER")
	gif := []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "anim.gif", gif), http.StatusBadRequest, "INVALID_COVER")
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "wide.png", pngImage(t, 5001, 10, false)), http.StatusBadRequest, "INVALID_COVER")
	// exactly 5000 is fine
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "edge.png", pngImage(t, 5000, 10, false)), http.StatusOK, "")

	big := pngImage(t, 1000, 1000, true) // random noise does not compress: ~3 MB
	if len(big) <= 2<<20 {
		t.Fatalf("test image only %d bytes", len(big))
	}
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "big.png", big), http.StatusRequestEntityTooLarge, "COVER_TOO_LARGE")

	// no file
	Expect(t, send(t, http.MethodPut, coverPath(nv.ID), author.Token, map[string]string{"Content-Type": "application/json"}, []byte("{}")), http.StatusBadRequest, "INVALID_REQUEST")
	if got := getNovel(t, author.Token, nv.ID); !got.HasCover {
		t.Fatal("failed uploads removed the valid cover")
	}
}

func TestNovelCoverIsPrivateAndGoesWithTheNovel(t *testing.T) {
	owner := newAuthor(t, "coverowner")
	other := newAuthor(t, "coverother")
	reader := Register(t, UniqueName("coverreader"), "password")
	nv := createNovel(t, owner.Token, "private cover")
	Expect(t, putMultipart(t, coverPath(nv.ID), owner.Token, "c.png", pngImage(t, 20, 30, false)), http.StatusOK, "")

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		Expect(t, Do(t, method, coverPath(nv.ID), other.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, method, coverPath(nv.ID), reader.Token, nil), http.StatusForbidden, "NOT_AUTHOR")
	}
	Expect(t, putMultipart(t, coverPath(nv.ID), other.Token, "c.png", pngImage(t, 20, 30, false)), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, coverPath(nv.ID), "", nil), http.StatusUnauthorized, "UNAUTHORIZED")

	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, owner.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, coverPath(nv.ID), owner.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestNovelCoverIsBackedUp(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "coverbackup")
	nv := createNovel(t, author.Token, "backed up cover")
	img := pngImage(t, 60, 90, false)
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "c.png", img), http.StatusOK, "")

	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	backup := r.Body
	Expect(t, Do(t, http.MethodDelete, coverPath(nv.ID), author.Token, nil), http.StatusNoContent, "")

	r = Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts map[string]int `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts["covers"] < 1 {
		t.Fatalf("restore counts %v", resp.Counts)
	}
	r = Do(t, http.MethodGet, coverPath(nv.ID), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	if !bytes.Equal(r.Body, img) {
		t.Fatal("restored cover differs")
	}
}
