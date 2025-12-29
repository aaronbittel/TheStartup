package request

import (
	"fmt"
	"io"
	"strings"

	"boot.dev/http/internal/headers"
)

type State string

const (
	stateInitalized State = "init"
	stateHeaders          = "headers"
	stateDone             = "done"

	bufferSize int = 8
	crlf           = "\r\n"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	state       State
}

func New() *Request {
	return &Request{
		state:   stateInitalized,
		Headers: headers.New(),
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	var (
		req         = New()
		readToIndex int
	)

	buf := make([]byte, bufferSize)
	for !req.done() {
		readN, err := reader.Read(buf[readToIndex:])
		if err != nil {
			return nil, err
		}
		readToIndex += readN
		if readToIndex >= cap(buf) {
			newBuf := make([]byte, cap(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}
		parsedN, err := req.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}
		if parsedN > 0 {
			copy(buf, buf[parsedN:])
			readToIndex -= parsedN
		}
	}

	return req, nil
}

func parseRequestLine(content string) (RequestLine, int, error) {
	requestLineRaw, _, found := strings.Cut(content, crlf)
	if !found {
		return RequestLine{}, 0, nil
	}

	parts := strings.Split(requestLineRaw, " ")
	if len(parts) != 3 {
		return RequestLine{}, 0, fmt.Errorf("error: requestLine - Missing Part(s)")
	}

	method := parts[0]
	if strings.ToUpper(method) != method {
		return RequestLine{}, 0, fmt.Errorf("error: invalid Method Name - Must be capitalized")
	}

	target := parts[1]

	versionRaw := parts[2]
	if versionRaw != "HTTP/1.1" {
		return RequestLine{}, 0, fmt.Errorf("error: invalid Version - Must be `HTTP/1.1`")
	}
	version := "1.1"

	return RequestLine{
			Method:        method,
			RequestTarget: target,
			HttpVersion:   version,
		},
		len(requestLineRaw) + 2,
		nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for !r.done() {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break
		}
		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	read := 0
	switch r.state {
	case stateInitalized:
		reqLine, n, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break
		}
		read = n
		r.RequestLine = reqLine
		r.state = stateHeaders
	case stateHeaders:
		parsedN, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if parsedN == 0 {
			break
		}
		read += parsedN
		if done {
			r.state = stateDone
			break
		}
	case stateDone:
		return 0, fmt.Errorf("error: trying to read data in a done state")
	default:
		return 0, fmt.Errorf("error: unknown state")
	}

	return read, nil
}

func (r Request) done() bool {
	return r.state == stateDone
}
