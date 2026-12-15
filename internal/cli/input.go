package cli

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/grahamhelton/atel/internal/model"
	"io"
)

// maxEventBytes bounds one recorded event. It is deliberately generous:
// legitimate tool results can be large, but a malfunctioning producer should
// fail visibly instead of exhausting memory or growing the database without
// limit.
const maxEventBytes = 16 << 20

func readBounded(r io.Reader, limit int64, what string) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes: %w", what, limit, model.ErrInvalid)
	}
	return raw, nil
}

// nextStreamLine returns one line, holding at most limit bytes. A longer line
// is copied to overflow as it is drained, so the child's stdout stays exact
// even though the line itself is not recorded, and oversized reports that.
func nextStreamLine(reader *bufio.Reader, limit int, overflow io.Writer) (line []byte, oversized bool, err error) {
	for {
		fragment, readErr := reader.ReadSlice('\n')
		if !oversized && len(line)+len(fragment) > limit {
			oversized = true
			if _, err := overflow.Write(line); err != nil {
				return nil, true, err
			}
			line = nil
		}
		if oversized {
			if _, err := overflow.Write(fragment); err != nil {
				return nil, true, err
			}
		} else {
			// ReadSlice aliases the reader buffer; copy before the next read.
			line = append(line, fragment...)
		}
		if errors.Is(readErr, bufio.ErrBufferFull) {
			continue
		}
		return line, oversized, readErr
	}
}
