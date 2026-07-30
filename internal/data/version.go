package data

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalidVersionFormat = errors.New("invalid version format")

type Version float32

func (v Version) MarshalJSON() ([]byte, error) {
	jsonValue := fmt.Sprintf("%f version", v)
	quotedJSONValue := strconv.Quote(jsonValue)

	return []byte(quotedJSONValue), nil
}

func (v *Version) UnmarshalJSON(jsonValue []byte) error {
	unquotedJSONValue, err := strconv.Unquote(string(jsonValue))
	if err != nil {
		return ErrInvalidVersionFormat
	}

	parts := strings.Split(unquotedJSONValue, " ")

	if len(parts) != 2 || parts[1] != "version" {
		return ErrInvalidVersionFormat
	}

	i, err := strconv.ParseFloat(parts[0], 32)
	if err != nil {
		return ErrInvalidVersionFormat
	}

	*v = Version(i)

	return nil
}
