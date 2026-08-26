package record

import (
	"fmt"
	"strconv"
	"strings"
)

func FormatEntry(e Entry) string {
	return fmt.Sprintf("%d|%s|%s|%s|%s", e.At, e.Kind, e.Zone, e.Detail, e.Fingerprint)
}

func ParseEntry(line string) (Entry, error) {
	parts := strings.Split(line, "|")
	if len(parts) != 5 {
		return Entry{}, fmt.Errorf("invalid record line")
	}
	at, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return Entry{}, err
	}
	return Entry{
		At:          at,
		Kind:        parts[1],
		Zone:        parts[2],
		Detail:      parts[3],
		Fingerprint: parts[4],
	}, nil
}
