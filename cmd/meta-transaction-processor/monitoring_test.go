package main

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DIMO-Network/server-garage/pkg/fibercommon"
	"github.com/stretchr/testify/require"
)

func TestMonitoringAppBoundsDecompressedBody(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write(make([]byte, fibercommon.DefaultMaxDecompressedBodyBytes+1))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Encoding", "gzip")

	resp, err := newMonitoringApp().Test(req, -1)
	require.NoError(t, err)
	defer resp.Body.Close() //nolint:errcheck
	require.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
}
