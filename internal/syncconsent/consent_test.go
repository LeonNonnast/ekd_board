package syncconsent

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestLocalizedTermsAndEvidence(t *testing.T) {
	ids := []uuid.UUID{uuid.MustParse("00000000-0000-4000-8000-000000000002"), uuid.MustParse("00000000-0000-4000-8000-000000000001")}
	hashes := map[string]bool{}
	for _, lang := range []string{"de", "en"} {
		terms, err := Terms(lang, ids)
		if err != nil {
			t.Fatal(err)
		}
		if terms.Purpose == "" || terms.Storage == "" || terms.Retention == "" || terms.Revocation == "" || terms.Version != "1.0" || terms.FrequencySeconds != 3600 || terms.RetentionDays != nil {
			t.Fatal("incomplete disclosure")
		}
		data, hash, err := Evidence(terms)
		if err != nil {
			t.Fatal(err)
		}
		var restored map[string]any
		if err = json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		if hashes[hash] || len(hash) != 64 {
			t.Fatal("localized hash collision")
		}
		hashes[hash] = true
		reversed, err := Terms(lang, []uuid.UUID{ids[1], ids[0]})
		if err != nil {
			t.Fatal(err)
		}
		_, again, _ := Evidence(reversed)
		if hash != again {
			t.Fatal("scope order changed evidence")
		}
		terms.Storage += " altered"
		_, changed, _ := Evidence(terms)
		if changed == hash {
			t.Fatal("disclosure change not hashed")
		}
	}
}
