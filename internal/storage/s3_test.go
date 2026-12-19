package storage

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/config"
)

func TestS3MovePrefixCopiesAllPages(t *testing.T) {
	var mu sync.Mutex
	copies := map[string]string{}
	listCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2":
			mu.Lock()
			listCalls++
			call := listCalls
			mu.Unlock()
			if call == 1 {
				if r.URL.Query().Get("prefix") != "tfstate/org1/ws1/" {
					t.Errorf("list prefix = %q", r.URL.Query().Get("prefix"))
				}
				fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>bucket</Name><Prefix>tfstate/org1/ws1/</Prefix>
  <KeyCount>1</KeyCount><MaxKeys>1</MaxKeys><IsTruncated>true</IsTruncated>
  <NextContinuationToken>page-2</NextContinuationToken>
  <Contents><Key>tfstate/org1/ws1/terraform.tfstate</Key><Size>4</Size></Contents>
</ListBucketResult>`)
				return
			}
			if r.URL.Query().Get("continuation-token") != "page-2" {
				t.Errorf("continuation token = %q", r.URL.Query().Get("continuation-token"))
			}
			fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>bucket</Name><Prefix>tfstate/org1/ws1/</Prefix>
  <KeyCount>1</KeyCount><MaxKeys>1</MaxKeys><IsTruncated>false</IsTruncated>
  <Contents><Key>tfstate/org1/ws1/state/h1.json</Key><Size>4</Size></Contents>
</ListBucketResult>`)
		case r.Method == http.MethodPut:
			mu.Lock()
			copies[strings.TrimPrefix(r.URL.Path, "/bucket/")] = r.Header.Get("X-Amz-Copy-Source")
			mu.Unlock()
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<CopyObjectResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><ETag>&quot;etag&quot;</ETag><LastModified>2026-01-01T00:00:00.000Z</LastModified></CopyObjectResult>`)
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.String(), http.StatusBadRequest)
		}
	}))
	defer server.Close()

	backend, err := NewS3(context.Background(), config.S3{
		Bucket: "bucket", Region: "us-east-1", Endpoint: server.URL,
		AccessKeyID: "key", SecretAccessKey: "secret", UsePathStyle: true,
	})
	if err != nil {
		t.Fatalf("NewS3() error = %v", err)
	}
	if err := backend.MovePrefix(context.Background(),
		"tfstate/org1/ws1/", "tfstate/org2/ws1/"); err != nil {
		t.Fatalf("MovePrefix() error = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(copies) != 2 {
		t.Fatalf("copies = %v, want 2 objects", copies)
	}
	for _, want := range []string{
		"tfstate/org2/ws1/terraform.tfstate",
		"tfstate/org2/ws1/state/h1.json",
	} {
		if _, ok := copies[want]; !ok {
			t.Errorf("missing copy to %q in %v", want, copies)
		}
	}
	source := copies["tfstate/org2/ws1/terraform.tfstate"]
	if source != "bucket/tfstate/org1/ws1/terraform.tfstate" && source != "/bucket/tfstate/org1/ws1/terraform.tfstate" {
		t.Errorf("copy source = %q", source)
	}
}
