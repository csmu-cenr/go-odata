package odataClient

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestODataClient_AddHeader(t *testing.T) {
	client := New("http://test.api/")
	client.AddHeader("X-Foo", "Bar")
	assert.Equal(t, "Bar", client.(*oDataClient).headers["x-foo"])
}

func TestExecuteHttpRequestWithoutResponse(t *testing.T) {
	const requestURL = "unsupported://test.api/"
	client := New(requestURL).(*oDataClient)
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	require.NoError(t, err)

	_, err = executeHttpRequest[struct{}](client, req)
	var requestErr Error
	require.ErrorAs(t, err, &requestErr)
	assert.Zero(t, requestErr.ErrorNo)
	assert.Equal(t, requestURL, requestErr.RequestUrl)
	require.Error(t, requestErr.InnerErr)
	assert.Contains(t, requestErr.Message, "unsupported protocol scheme")
}
