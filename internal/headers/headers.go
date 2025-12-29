package headers

import (
	"bytes"
	"fmt"
	"strings"
)

var (
	ErrorMalformedHeaderField = fmt.Errorf("malformed header field")
	ErrorMalformedFieldName   = fmt.Errorf("malformed field name")
)

type Headers map[string]string

var crlf = []byte("\r\n")

func (h Headers) Parse(data []byte) (int, bool, error) {
	idx := bytes.Index(data, crlf)
	if idx == -1 {
		return 0, false, nil
	}

	if idx == 0 {
		return len(crlf), true, nil
	}

	header := data[:idx]
	colonIdx := bytes.IndexByte(header, ':')
	if colonIdx == -1 {
		return 0, false, ErrorMalformedHeaderField
	}

	fieldName, fieldValue := header[:colonIdx], header[colonIdx+1:]
	if len(fieldName) == 0 || fieldName[len(fieldName)-1] == ' ' {
		return 0, false, ErrorMalformedHeaderField
	}

	fieldName = bytes.TrimSpace(fieldName)
	fieldValue = bytes.TrimSpace(fieldValue)

	if !validFieldName(fieldName) {
		return 0, false, ErrorMalformedFieldName
	}

	h.Set(string(fieldName), string(fieldValue))

	return idx + len(crlf), false, nil
}

func validFieldName(fieldname []byte) bool {
	for _, b := range fieldname {
		if !(isUpper(b) || isLower(b) || isDigit(b) || isSpecial(b)) {
			return false
		}
	}
	return true
}

func New() Headers {
	return make(Headers)
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func (h Headers) Set(key, value string) {
	k := strings.ToLower(key)
	if v, ok := h[k]; ok {
		h[k] = fmt.Sprintf("%s,%s", v, value)
	} else {
		h[k] = value
	}
}

func (h Headers) ForEach(cb func(n, v string)) {
	for n, v := range h {
		cb(n, v)
	}
}

func (h Headers) Len() int {
	return len(h)
}

func isUpper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func isLower(b byte) bool {
	return b >= 'a' && b <= 'z'
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

var specialChars = []byte("!#$%&'*+-.^_`|~")

func isSpecial(b byte) bool {
	return bytes.Contains(specialChars, []byte{b})
}
