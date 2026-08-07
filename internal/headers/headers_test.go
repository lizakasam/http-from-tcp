package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseHeaders(t *testing.T) {
	// valid single header → key stored lowercase
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// valid mixed-case keys → stored lowercase
	headers = NewHeaders()
	data = []byte("HOST: localhost:42069\r\nConTent-TyPe: application/json\r\n\r\n")
	offset := 0
	n, done, err = headers.Parse(data[offset:])
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)
	offset += n

	n, done, err = headers.Parse(data[offset:])
	require.NoError(t, err)
	assert.Equal(t, "application/json", headers["content-type"])
	assert.False(t, done)
	offset += n

	// blank line → end of headers
	n, done, err = headers.Parse(data[offset:])
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// invalid spacing before key
	headers = NewHeaders()
	data = []byte("       Host: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// invalid whitespace between key and colon
	headers = NewHeaders()
	data = []byte("Host : localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// invalid whitespace between key and colon (mixed case)
	headers = NewHeaders()
	data = []byte("ConTent-length : 234\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// invalid character in header key
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// no CRLF yet -> needs more data
	headers = NewHeaders()
	data = []byte("Host: localhost:42069")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
	assert.Len(t, headers, 0)

	// multiple values assigned to a single key
	headers = NewHeaders()
	data = []byte("Set-Person: lane-loves-go\r\nSet-Person: prime-loves-zig\r\nSet-Person: tj-loves-ocaml\r\n\r\n")
	offset = 0
	done = false
	for !done {
		n, done, err = headers.Parse(data[offset:])
		require.NoError(t, err)
		offset += n
	}
	assert.Equal(t, "lane-loves-go, prime-loves-zig, tj-loves-ocaml", headers["set-person"])
	require.NotNil(t, headers)
	assert.True(t, done)

	// same value repeated → still merged, comma-separated
	headers = NewHeaders()
	data = []byte("Set-Person: lane-loves-go\r\nSet-Person: lane-loves-go\r\n\r\n")
	offset = 0
	done = false
	for !done {
		n, done, err = headers.Parse(data[offset:])
		require.NoError(t, err)
		offset += n
	}
	assert.Equal(t, "lane-loves-go, lane-loves-go", headers["set-person"])
	require.NotNil(t, headers)
	assert.True(t, done)
}
