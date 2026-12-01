package wise

import (
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/samber/oops"
)

// TestCatalogEntriesMatchTheirDerivedErrors pins the property the SDK
// failure catalog exists for: every error minted from an entry through
// newCoded or wrapCoded matches that entry with errors.Is through the
// SDK's oops context layers, matches no OTHER entry, and classifies as the
// entry's family.
func TestCatalogEntriesMatchTheirDerivedErrors(t *testing.T) {
	t.Parallel()

	for _, entry := range catalogEntries() {
		derived := oops.Wrapf(
			oops.Wrapf(
				wrapCoded(oops.New("wire cause"), entry, "detail with % signs"),
				"map response",
			),
			"call endpoint",
		)
		if !errors.Is(derived, entry) {
			t.Errorf("errors.Is(wrapCoded(%s), entry) = false through oops layers", entry.ErrorCode())
		}

		fresh := oops.Wrapf(newCoded(entry, "other detail"), "validate request")
		if !errors.Is(fresh, entry) {
			t.Errorf("errors.Is(newCoded(%s), entry) = false through oops layers", entry.ErrorCode())
		}

		if errorfamily.Classify(derived) != entry.ErrorFamily() {
			t.Errorf(
				"Classify(derived %s) = %s, want %s",
				entry.ErrorCode(),
				errorfamily.Classify(derived),
				entry.ErrorFamily(),
			)
		}

		for _, other := range catalogEntries() {
			if other != entry && errors.Is(derived, other) {
				t.Errorf("derived %s also matches %s", entry.ErrorCode(), other.ErrorCode())
			}
		}
	}
}

// TestPublicConstructorsReturnCodedErrors pins the two public constructors
// that used to return uncoded oops errors: a consumer calling them directly
// now gets a classifiable Rejection it can match by name.
func TestPublicConstructorsReturnCodedErrors(t *testing.T) {
	t.Parallel()

	_, err := NewCurrency("AB")
	if !errors.Is(err, ErrCurrencyInvalidLength) {
		t.Errorf("NewCurrency(\"AB\") does not match ErrCurrencyInvalidLength: %v", err)
	}

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("Classify(NewCurrency) = %s, want Rejection", errorfamily.Classify(err))
	}

	if _, err := NewCurrency("E1R"); !errors.Is(err, ErrCurrencyInvalidCharacters) {
		t.Errorf("NewCurrency(\"EURO\") does not match ErrCurrencyInvalidCharacters: %v", err)
	}

	if _, err := NewCurrency("eur"); !errors.Is(err, ErrCurrencyInvalidCharacters) {
		t.Errorf("NewCurrency(\"eur\") does not match ErrCurrencyInvalidCharacters: %v", err)
	}

	_, err = ParseWebhookPublicKey([]byte("not a pem block"))
	if !errors.Is(err, ErrWebhookKeyNoPEMBlock) {
		t.Errorf("ParseWebhookPublicKey(junk) does not match ErrWebhookKeyNoPEMBlock: %v", err)
	}

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Errorf("Classify(ParseWebhookPublicKey) = %s, want Rejection", errorfamily.Classify(err))
	}
}
