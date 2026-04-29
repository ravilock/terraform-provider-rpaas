// Copyright 2021 tsuru authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package provider

import (
	"errors"
	"net/http"

	rpaas_client "github.com/tsuru/rpaas-operator/pkg/rpaas/client"
)

func isNotFoundError(err error) bool {
	var unexpectedStatusErr *rpaas_client.ErrUnexpectedStatusCode
	return errors.As(err, &unexpectedStatusErr) && unexpectedStatusErr.Status == http.StatusNotFound
}
