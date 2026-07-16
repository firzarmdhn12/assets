package validationutil

import (
	"github.com/trustwallet/assets-go-libs/validation"
)

// CompositeOrNil returns compErr when it holds one or more errors, otherwise nil.
func CompositeOrNil(compErr *validation.ErrComposite) error {
	if compErr.Len() > 0 {
		return compErr
	}

	return nil
}
