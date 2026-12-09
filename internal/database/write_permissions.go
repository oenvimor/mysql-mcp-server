package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var ErrWritePermission = errors.New("cannot confirm write permissions")

// SHOW GRANTS quotes schema and table identifiers with backticks.
var objectGrant = regexp.MustCompile("^(GRANT|REVOKE) (.+?) ON (\\*|`(?:``|[^`])+`)\\.(\\*|`(?:``|[^`])+`) (?:TO|FROM) ")

func checkWritePermission(ctx context.Context, conn *sql.Conn, database string) error {
	rows, err := conn.QueryContext(ctx, "SHOW GRANTS")
	if err != nil {
		return fmt.Errorf("%w: read current account grants: %w", ErrWritePermission, err)
	}
	defer rows.Close()

	var grants []string
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			return fmt.Errorf("%w: %w", ErrWritePermission, err)
		}
		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%w: %w", ErrWritePermission, err)
	}
	if !hasWriteGrant(grants, database) {
		return ErrWritePermission
	}
	return nil
}

func hasWriteGrant(grants []string, database string) bool {
	global := make(map[string]bool)
	revoked := make(map[string]bool)
	schema := quoteIdentifier(database)
	for _, grant := range grants {
		parts := objectGrant.FindStringSubmatch(grant)
		if parts == nil || (parts[3] != "*" && parts[3] != schema) {
			continue
		}
		for _, privilege := range []string{"INSERT", "UPDATE", "DELETE", "CREATE", "ALTER", "DROP", "INDEX", "CREATE VIEW", "CREATE ROUTINE", "ALTER ROUTINE", "TRIGGER"} {
			if !includesPrivilege(parts[2], privilege) {
				continue
			}
			switch {
			case parts[1] == "REVOKE":
				revoked[privilege] = true
			case parts[3] == "*":
				global[privilege] = true
			default:
				return true
			}
		}
	}
	for privilege := range global {
		if !revoked[privilege] {
			return true
		}
	}
	return false
}

func includesPrivilege(granted, privilege string) bool {
	if granted == "ALL PRIVILEGES" {
		return true
	}
	for _, entry := range strings.Split(granted, ", ") {
		if entry == privilege || strings.HasPrefix(entry, privilege+" (") {
			return true
		}
	}
	return false
}
