package mysql

import (
	"fmt"
	"regexp"
)

// Quoted MySQL identifiers may start with a digit. Laravel table prefixes
// have historically accepted digits in that position.
var sqlIdentifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func QuoteIdentifier(value string) (string, error) {
	if !sqlIdentifier.MatchString(value) {
		return "", fmt.Errorf("invalid SQL identifier")
	}
	return "`" + value + "`", nil
}

func quoteIdentifier(value string) (string, error) { return QuoteIdentifier(value) }
