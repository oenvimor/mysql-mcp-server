package database

import "testing"

func TestReadOnlySQL(t *testing.T) {
	for _, query := range []string{
		"SELECT 1;",
		"SELECT COUNT(*) FROM moment FORCE INDEX (idx_type_status_ctime) WHERE type IN (0, 1)",
		"SELECT CAST(a.id AS CHAR) FROM account a JOIN user u ON u.account_id = a.id WHERE a.tid = 'a;b#c'",
		"WITH recent AS (SELECT id FROM moment) SELECT id FROM recent",
	} {
		if err := readOnlySQL(query); err != nil {
			t.Errorf("%q: %v", query, err)
		}
	}
	for _, query := range []string{
		"UPDATE account SET id = 1",
		"WITH x AS (SELECT 1) DELETE FROM account",
		"SELECT id INTO OUTFILE '/tmp/result' FROM account",
		"SELECT GET_LOCK('test', 1)",
		"SELECT custom_function()",
		"SELECT db.COUNT(*)",
		"SELECT 函数()",
		"SELECT 1; DELETE FROM account",
		"SELECT 1 /*! INTO OUTFILE '/tmp/result' */",
		"SELECT @x := 1",
		"SELECT id FROM account FOR UPDATE",
	} {
		if err := readOnlySQL(query); err == nil {
			t.Errorf("accepted %q", query)
		}
	}
}
