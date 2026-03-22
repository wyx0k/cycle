package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// StringArr is a []string that serialises as a JSON array in the database.
type StringArr []string

func (s StringArr) Value() (driver.Value, error) {
	b, err := json.Marshal(s)
	return string(b), err
}

func (s *StringArr) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	case nil:
		*s = StringArr{}
		return nil
	default:
		return fmt.Errorf("StringArr: unsupported type %T", src)
	}
	return json.Unmarshal(raw, s)
}

func (s StringArr) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(s))
}

func (s *StringArr) UnmarshalJSON(b []byte) error {
	var v []string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*s = v
	return nil
}

// Selector is a [][]string rule selector stored as JSON.
// Outer slice = OR groups, inner slice = AND terms.
// Term "*" = all, "foo" = exact match, "foo*" = prefix match.
// Defaults to [["*"]] (match all) when empty or invalid.
type Selector [][]string

func (s Selector) Value() (driver.Value, error) {
	if s == nil {
		return `[["*"]]`, nil
	}
	b, err := json.Marshal(s)
	return string(b), err
}

func (s *Selector) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	case nil:
		*s = Selector{{"*"}}
		return nil
	default:
		return fmt.Errorf("Selector: unsupported type %T", src)
	}
	if err := json.Unmarshal(raw, s); err != nil || len(*s) == 0 {
		*s = Selector{{"*"}}
	}
	return nil
}

func (s Selector) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte(`[["*"]]`), nil
	}
	return json.Marshal([][]string(s))
}

func (s *Selector) UnmarshalJSON(b []byte) error {
	var v [][]string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if len(v) == 0 {
		*s = Selector{{"*"}}
		return nil
	}
	*s = v
	return nil
}

