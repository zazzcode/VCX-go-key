package seed

import (
	"os"
	"path/filepath"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
)

// alicePNG is alice's picture: one pixel, of the value the lab marks its own data with. The bytes are fixed, so every
// run and every reset seeds the same file and the same record.
var alicePNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x00, 0x00, 0x00, 0x00, 0x3a, 0x7e, 0x9b,
	0x55, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0xd0, 0x02, 0x00, 0x00,
	0x2c, 0x00, 0x2b, 0xcc, 0x7a, 0xe8, 0xe6, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

// alicePDF is alice's note: a page of the lab's own making, with the lab's marker in it. The bytes are fixed.
var alicePDF = []byte("%PDF-1.4\n% zazzles-lab-marker\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
	"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>\nendobj\n" +
	"xref\n0 4\ntrailer\n<< /Size 4 /Root 1 0 R >>\nstartxref\n0\n%%EOF\n")

// aliceDocuments is alice's two documents: the file each record points at, and the record the store holds of it. The
// stored names are fixed, so a request written for the lab finds the same documents every run.
var aliceDocuments = []struct {
	id           string
	storedName   string
	originalName string
	mimeType     string
	body         []byte
}{
	{"d-alice-picture", "alice-picture.png", "picture.png", "image/png", alicePNG},
	{"d-alice-notes", "alice-notes.pdf", "notes.pdf", "application/pdf", alicePDF},
}

// putDocuments writes the files of the fake data into the directory and answers their records for the store.
func putDocuments(dir string) ([]store.Document, error) {
	records := make([]store.Document, 0, len(aliceDocuments))
	for _, one := range aliceDocuments {
		if err := os.WriteFile(filepath.Join(dir, one.storedName), one.body, 0o600); err != nil {
			return nil, err
		}
		records = append(records, store.Document{
			ID: one.id, UserID: "u-alice", StoredName: one.storedName, OriginalName: one.originalName,
			MimeType: one.mimeType, Size: int64(len(one.body)), CreatedAt: labdata.Start,
		})
	}
	return records, nil
}
