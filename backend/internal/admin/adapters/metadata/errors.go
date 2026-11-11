package metadata

import (
	"errors"
	"fmt"
	"net/url"

	"tecnocable-go/backend/internal/admin/application"
)

// net/http wraps failures in url.Error including the credential-bearing URL.
func safeProviderError(err error) error {
	var transportError *url.Error
	if errors.As(err, &transportError) {
		err = transportError.Err
	}
	return fmt.Errorf("%w: %v", application.ErrMetadataUnavailable, err)
}
