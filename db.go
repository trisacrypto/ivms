package ivms

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Storage of persons, addresses, and whole payloads in a database column as
// JSON. Each type that [UnmarshalLegacyJSON] loads can be scanned from a column
// and stored in one.

var (
	_ sql.Scanner = (*IdentityPayload)(nil)
	_ sql.Scanner = (*Person)(nil)
	_ sql.Scanner = (*NaturalPerson)(nil)
	_ sql.Scanner = (*LegalPerson)(nil)
	_ sql.Scanner = (*Address)(nil)

	_ driver.Valuer = IdentityPayload{}
	_ driver.Valuer = Person{}
	_ driver.Valuer = NaturalPerson{}
	_ driver.Valuer = LegalPerson{}
	_ driver.Valuer = Address{}
)

// Scan implements [sql.Scanner], replacing the payload with the JSON of a
// column. It reads what [UnmarshalLegacyJSON] does, so it can load rows written
// by the trisa/pkg/ivms101 package. NULL or a JSON null clears the payload, and
// it is left unchanged on an error.
func (p *IdentityPayload) Scan(src any) error {
	return scanJSON(src, p)
}

// Value implements [driver.Valuer], storing the payload as the bytes of its
// JSON. It does not validate the payload. A nil pointer is stored as NULL.
func (p IdentityPayload) Value() (driver.Value, error) {
	return jsonValue(p)
}

// Scan implements [sql.Scanner] as [IdentityPayload.Scan] does.
func (p *Person) Scan(src any) error {
	return scanJSON(src, p)
}

// Value implements [driver.Valuer] as [IdentityPayload.Value] does. It returns
// [ErrInvalidPerson] unless exactly one of the natural and legal person is set.
func (p Person) Value() (driver.Value, error) {
	return jsonValue(p)
}

// Scan implements [sql.Scanner] as [IdentityPayload.Scan] does.
func (p *NaturalPerson) Scan(src any) error {
	return scanJSON(src, p)
}

// Value implements [driver.Valuer] as [IdentityPayload.Value] does.
func (p NaturalPerson) Value() (driver.Value, error) {
	return jsonValue(p)
}

// Scan implements [sql.Scanner] as [IdentityPayload.Scan] does.
func (p *LegalPerson) Scan(src any) error {
	return scanJSON(src, p)
}

// Value implements [driver.Valuer] as [IdentityPayload.Value] does.
func (p LegalPerson) Value() (driver.Value, error) {
	return jsonValue(p)
}

// Scan implements [sql.Scanner] as [IdentityPayload.Scan] does.
func (a *Address) Scan(src any) error {
	return scanJSON(src, a)
}

// Value implements [driver.Valuer] as [IdentityPayload.Value] does.
func (a Address) Value() (driver.Value, error) {
	return jsonValue(a)
}

// scanJSON replaces v with the JSON of a column, which a driver may give as
// bytes or as text.
func scanJSON[T legacyValue](src any, v *T) error {
	var data []byte
	switch src := src.(type) {
	case nil:
		*v = *new(T)
		return nil
	case []byte:
		data = src
	case string:
		data = []byte(src)
	default:
		return fmt.Errorf("%w: %T", ErrScanType, src)
	}

	// Load into an empty value, so that a JSON null clears v as NULL does.
	var decoded T
	if err := UnmarshalLegacyJSON(data, &decoded); err != nil {
		return err
	}
	*v = decoded
	return nil
}

// jsonValue gives the bytes to store, which is what trisa stored.
func jsonValue(v any) (driver.Value, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return data, nil
}
