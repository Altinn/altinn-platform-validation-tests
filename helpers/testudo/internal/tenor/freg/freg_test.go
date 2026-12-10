package freg

import (
	"bufio"
	"fmt"
	"os"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/jsontest"
)

// testdata/documents.jsonl has, one per line, freg documents from Tenor that
// together have every field and kind of value in the sample the types were
// checked against.
func TestFolkeregisterpersonFollowsTenor(t *testing.T) {
	f, err := os.Open("testdata/documents.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	n := 0
	for sc.Scan() {
		n++
		doc := append([]byte(nil), sc.Bytes()...)
		t.Run(fmt.Sprintf("line %d", n), func(t *testing.T) {
			jsontest.RoundTrip(t, doc, &Folkeregisterperson{})
		})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no documents in testdata/documents.jsonl")
	}
}
