package dbutil

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// UUIDToString converts pgtype.UUID to string
func UUIDToString(uuid pgtype.UUID) string {
	if !uuid.Valid {
		return ""
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		uuid.Bytes[0:4],
		uuid.Bytes[4:6],
		uuid.Bytes[6:8],
		uuid.Bytes[8:10],
		uuid.Bytes[10:16])
}

// TextToString converts pgtype.Text to string
func TextToString(text pgtype.Text) string {
	if !text.Valid {
		return ""
	}
	return text.String
}

// TimestampToTime converts pgtype.Timestamp/Timestamptz to time.Time
func TimestampToTime(ts pgtype.Timestamp) interface{} {
	if !ts.Valid {
		return nil
	}
	return ts.Time
}

// StringToUUID converts a string to pgtype.UUID
func StringToUUID(s string) (pgtype.UUID, error) {
	var uuid pgtype.UUID
	err := uuid.Scan(s)
	return uuid, err
}
