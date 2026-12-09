package database

import "testing"

func TestHasWriteGrant(t *testing.T) {
	for _, tc := range []struct {
		name   string
		grants []string
		want   bool
	}{
		{"read only", []string{"GRANT SELECT ON *.* TO user"}, false},
		{"other schema", []string{"GRANT INSERT ON `other`.* TO user"}, false},
		{"schema write", []string{"GRANT SELECT, INSERT ON `app`.* TO user"}, true},
		{"table write", []string{"GRANT UPDATE ON `app`.`items` TO user"}, true},
		{"global write", []string{"GRANT ALL PRIVILEGES ON *.* TO user"}, true},
		{"restriction", []string{"GRANT INSERT ON *.* TO user", "REVOKE INSERT ON `app`.* FROM user"}, false},
		{"partial restriction", []string{"GRANT DELETE, INSERT ON *.* TO user", "REVOKE INSERT ON `app`.* FROM user"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasWriteGrant(tc.grants, "app"); got != tc.want {
				t.Errorf("hasWriteGrant() = %v, want %v", got, tc.want)
			}
		})
	}
}
