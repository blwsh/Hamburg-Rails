package domain

import (
	"fmt"
	"regexp"
	"strings"
)

// townRegex matches valid town codes: 1 to 16 alphabetic characters.
var townRegex = regexp.MustCompile(`^[A-Za-z]{1,16}$`)

var (
	ErrEmptyTownCode   = fmt.Errorf("town code cannot be empty")
	ErrInvalidTownCode = fmt.Errorf("invalid town code")
)

// Town represents a town identified by a code.
type Town string

// NewTown creates a new Town instance after validating the code.
// It returns an error if the code is empty or invalid.
// Valid codes consist of 1 to 16 alphabetic characters.
// The town code is stored in uppercase.
func NewTown(code string) (Town, error) {
	if code == "" {
		return "", ErrEmptyTownCode
	}

	if !townRegex.MatchString(code) {
		return "", ErrInvalidTownCode
	}

	return Town(strings.ToUpper(code)), nil
}

func (t Town) String() string {
	return string(t)
}

// Ensure TownParser implements NodeParser[Town].
var _ NodeParser[Town] = (*TownParser)(nil)

// TownParser implements NodeParser for Town type.
type TownParser struct{}

func (p TownParser) Parse(s string) (Town, error) {
	return NewTown(s)
}

func (p TownParser) Format(t Town) string {
	return t.String()
}
