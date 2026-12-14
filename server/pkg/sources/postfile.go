package sources

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxPostFileLine = 16 << 20

var (
	ErrPostFile    = errors.New("invalid post file")
	ErrURLRequired = errors.New("url required")
	ErrNotString   = errors.New("must be a string")
)

func ParsePostFile(r io.Reader, emit func(SavedPost) error) error {
	br := bufio.NewReader(r)

	first, err := peekNonSpace(br)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}

		return err
	}

	if first == '[' {
		return parsePostArray(br, emit)
	}

	return parsePostLines(br, emit)
}

func LooksLikePostFile(head []byte) bool {
	i := bytes.IndexByte(head, '{')
	if i < 0 {
		return false
	}

	dec := json.NewDecoder(bytes.NewReader(head[i:]))
	if _, err := dec.Token(); err != nil {
		return false
	}

	for dec.More() {
		key, err := dec.Token()
		if err != nil || key == "url" {
			return err == nil
		}

		var value json.RawMessage
		if dec.Decode(&value) != nil {
			return false
		}
	}

	return false
}

func peekNonSpace(br *bufio.Reader) (byte, error) {
	for {
		b, err := br.ReadByte()
		if err != nil {
			return 0, err
		}

		if strings.IndexByte(" \t\r\n", b) < 0 {
			return b, br.UnreadByte()
		}
	}
}

func parsePostArray(br *bufio.Reader, emit func(SavedPost) error) error {
	dec := json.NewDecoder(br)

	if _, err := dec.Token(); err != nil {
		return fmt.Errorf("%w: %w", ErrPostFile, err)
	}

	for n := 1; dec.More(); n++ {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}

		if err := emitPost(raw, n, emit); err != nil {
			return err
		}
	}

	return nil
}

func parsePostLines(br *bufio.Reader, emit func(SavedPost) error) error {
	sc := bufio.NewScanner(br)
	sc.Buffer(nil, maxPostFileLine)

	for n := 1; sc.Scan(); n++ {
		if line := bytes.TrimSpace(sc.Bytes()); len(line) > 0 {
			if err := emitPost(line, n, emit); err != nil {
				return err
			}
		}
	}

	return sc.Err()
}

func emitPost(raw []byte, n int, emit func(SavedPost) error) error {
	var p SavedPost

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()

	if err := dec.Decode(&p); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Value == "number" && typeErr.Type.String() == "string" {
			return fmt.Errorf("line %d: %s %w", n, typeErr.Field, ErrNotString)
		}

		return fmt.Errorf("line %d: %w", n, err)
	}

	if p.URL == "" {
		return fmt.Errorf("line %d: %w", n, ErrURLRequired)
	}

	return emit(p)
}
