package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {
	// Test: Good Header Line (Done)
	headers := New()
	data := []byte("HoSt: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.Equal(t, "localhost:42069", headers.Get("HosT"))
	assert.Equal(t, "", headers.Get("missingkey"))
	assert.Equal(t, n, 23)
	assert.False(t, done)

	// Test: Good Header Line (Not Done)
	headers = New()
	data = []byte("HosT: localhost:42069\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers.Get("host"))
	assert.Equal(t, n, 23)
	assert.False(t, done)

	// Test: Malformed Header (space between fieldName and Colon)
	headers = New()
	data = []byte("       Host : localhost:8000          \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Good Header (optional white space)
	headers = New()
	data = []byte("       Host: localhost:8000          \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:8000", headers.Get("host"))
	assert.Equal(t, 39, n)
	assert.False(t, done)

	// Test: Incomplete Header
	headers = New()
	data = []byte("Host: localhost")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Headers Done
	headers = New()
	data = []byte("\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// Test: Good multiple Headers
	headers = New()
	data = []byte("Foo: Bar\r\nHost: localhost:8000\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "Bar", headers.Get("fOo"))
	assert.Equal(t, 10, n)
	assert.False(t, done)
	data = data[n:]

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "Bar", headers.Get("foo"))
	assert.Equal(t, "localhost:8000", headers.Get("HOST"))
	assert.Equal(t, 22, n)
	assert.False(t, done)
	data = data[n:]

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "Bar", headers.Get("foo"))
	assert.Equal(t, "localhost:8000", headers.Get("host"))
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// Test: Invalid FieldName
	headers = New()
	data = []byte("H@ost: localhost:8000\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Header Multiple Values
	headers = New()
	headers.Set("foo", "bar")
	data = []byte("Foo: Baz\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 10, n)
	assert.Equal(t, "bar,Baz", headers.Get("foo"))
	assert.False(t, done)
}
