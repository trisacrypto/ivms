package ivms

import (
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/stretchr/testify/require"
	"modernc.org/sqlite"
)

// Importing the driver registers it as "sqlite". The import is used here rather
// than being blank, because msgp would copy a blank one into msgp_gen.go and
// make SQLite a dependency of this package.
var _ driver.Driver = (*sqlite.Driver)(nil)

// openDB opens an empty in-memory database with a table of one JSON column.
func openDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err, "the database should open")
	t.Cleanup(func() { require.NoError(t, db.Close(), "the database should close") })

	// Each connection to :memory: has its own database, so use only one.
	db.SetMaxOpenConns(1)

	_, err = db.Exec("CREATE TABLE records (id INTEGER PRIMARY KEY, data BLOB)")
	require.NoError(t, err, "the table should be created")
	return db
}

// insert stores a value in a new row and returns its ID.
func insert(t *testing.T, db *sql.DB, value any) (id int64) {
	t.Helper()

	result, err := db.Exec("INSERT INTO records (data) VALUES (?)", value)
	require.NoError(t, err, "the value should be stored")
	id, err = result.LastInsertId()
	require.NoError(t, err, "the row should have an ID")
	return id
}

// scan reads the column of a row into dest.
func scan(db *sql.DB, id int64, dest any) error {
	return db.QueryRow("SELECT data FROM records WHERE id = ?", id).Scan(dest)
}

// scanner is a pointer to a type that can be scanned from a column.
type scanner[T legacyValue] interface {
	*T
	sql.Scanner
}

// testDatabase stores and loads the type whose old form is in the fixture.
func testDatabase[T interface {
	legacyValue
	driver.Valuer
}, P scanner[T]](db *sql.DB, fixture string) func(*testing.T) {
	return func(t *testing.T) {
		data := readFixture(t, "trisa", fixture)
		expected := loadLegacy[T](t, data)

		// Rows that trisa wrote hold bytes, but a column may also hold text.
		for name, stored := range map[string]any{"bytes": data, "text": string(data)} {
			var actual T
			require.NoError(t, scan(db, insert(t, db, stored), P(&actual)), "an old row of %s should load", name)
			require.Equal(t, expected, actual, "an old row of %s should load as the JSON does", name)
		}

		// What Value writes is read back unchanged, from a value or a pointer.
		for name, stored := range map[string]any{"value": expected, "pointer": &expected} {
			var actual T
			require.NoError(t, scan(db, insert(t, db, stored), P(&actual)), "a stored %s should load", name)
			require.Equal(t, expected, actual, "a stored %s should be unchanged", name)
		}

		// A value that is not set is stored as JSON null or NULL, and clears the
		// destination either way.
		for name, stored := range map[string]any{"NULL": nil, "nil pointer": (*T)(nil), "JSON null": []byte("null")} {
			actual := expected
			require.NoError(t, scan(db, insert(t, db, stored), P(&actual)), "%s should load", name)
			require.Zero(t, actual, "%s should clear the value", name)
		}

		var optional *T
		require.NoError(t, scan(db, insert(t, db, (*T)(nil)), &optional), "NULL should load into a pointer")
		require.Nil(t, optional, "NULL should leave no value")

		// A row that cannot be loaded leaves the destination unchanged.
		for name, stored := range map[string]any{"empty": []byte{}, "not JSON": "nope", "wrong JSON": "[1]", "a number": 42} {
			actual := expected
			require.Error(t, scan(db, insert(t, db, stored), P(&actual)), "%s should not load", name)
			require.Equal(t, loadLegacy[T](t, data), actual, "%s should leave the value unchanged", name)
		}
	}
}

func TestDatabase(t *testing.T) {
	db := openDB(t)

	t.Run("IdentityPayload", testDatabase[IdentityPayload](db, "identity_payload.json"))
	t.Run("IdentityPayloadProtoJSON", testDatabase[IdentityPayload](db, "identity_payload.pb.json"))
	t.Run("Person", testDatabase[Person](db, "person_legal_person.json"))
	t.Run("NaturalPerson", testDatabase[NaturalPerson](db, "natural_person.json"))
	t.Run("LegalPerson", testDatabase[LegalPerson](db, "legal_person.json"))
	t.Run("Address", testDatabase[Address](db, "address.json"))
}

func TestDatabaseZeroValues(t *testing.T) {
	db := openDB(t)

	// The loader must not give defaults to what Value wrote as empty, such as the
	// payload version that it assumes for old data without one.
	var payload IdentityPayload
	require.NoError(t, scan(db, insert(t, db, IdentityPayload{}), &payload), "an empty payload should load")
	require.Equal(t, IdentityPayload{}, payload, "an empty payload should be unchanged")

	var address Address
	require.NoError(t, scan(db, insert(t, db, Address{}), &address), "an empty address should load")
	require.Equal(t, Address{}, address, "an empty address should be unchanged")

	_, err := db.Exec("INSERT INTO records (data) VALUES (?)", Person{})
	require.ErrorIs(t, err, ErrInvalidPerson, "a person of neither kind cannot be stored")

	err = (&Address{}).Scan(true)
	require.ErrorIs(t, err, ErrScanType, "only bytes and text can be scanned")
}
