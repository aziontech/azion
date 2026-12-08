package storage

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"

	msg "github.com/aziontech/azion-cli/messages/storage"
)

// codeBucketReferenced is the API error code for a bucket that cannot be
// deleted because another resource (today, a storage connector) points at it.
const codeBucketReferenced = "17016"

// BucketReference is one resource that keeps a bucket from being deleted,
// as the API names it in errors[].meta.references.
type BucketReference struct {
	Name string
	ID   int64
	// Kind is what the resource is, such as "connector". The API does not
	// send it; callers fill it in when they can tell, and leave it empty
	// otherwise.
	Kind string
}

func (r BucketReference) String() string {
	if r.Kind != "" {
		return fmt.Sprintf("%s %s (id: %d)", r.Kind, r.Name, r.ID)
	}
	return fmt.Sprintf("%s (id: %d)", r.Name, r.ID)
}

// BucketReferencedError is returned by DeleteBucket when the API answers 409
// with code 17016. The API does not say what kind of resource each reference
// is; the bucket delete command looks that up for its message.
type BucketReferencedError struct {
	Bucket     string
	References []BucketReference
	// Raw is the API's meta.references text, kept for when it cannot be parsed.
	Raw string
}

func (e *BucketReferencedError) Error() string {
	refs := e.Raw
	if len(e.References) > 0 {
		names := make([]string, len(e.References))
		for i, r := range e.References {
			names[i] = r.String()
		}
		refs = strings.Join(names, ", ")
	}
	return fmt.Sprintf(msg.ERROR_BUCKET_REFERENCED, e.Bucket, refs)
}

// "name (id: 123)", possibly several separated by commas.
var referenceRe = regexp.MustCompile(`\s*(.+?)\s*\(id:\s*(\d+)\)`)

// parseBucketReferenced returns a *BucketReferencedError when body is the
// API's 17016 error, and nil otherwise.
func parseBucketReferenced(bucket, body string) *BucketReferencedError {
	var raw string
	found := false
	gjson.Get(body, "errors").ForEach(func(_, e gjson.Result) bool {
		if e.Get("code").String() == codeBucketReferenced {
			raw = e.Get("meta.references").String()
			found = true
			return false
		}
		return true
	})
	if !found {
		return nil
	}

	refErr := &BucketReferencedError{Bucket: bucket, Raw: raw}
	for _, m := range referenceRe.FindAllStringSubmatch(raw, -1) {
		id, err := strconv.ParseInt(m[2], 10, 64)
		if err != nil {
			continue
		}
		refErr.References = append(refErr.References, BucketReference{
			Name: strings.TrimLeft(m[1], ", "),
			ID:   id,
		})
	}
	return refErr
}
