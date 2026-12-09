package database

import (
	"errors"
	"regexp"
	"strings"
)

var sqlToken = regexp.MustCompile(`'(?:''|[^'])*'|"(?:""|[^"])*"|\x60(?:\x60\x60|[^\x60])*\x60|[a-zA-Z0-9_$]+|[^[:space:]]`)

var readOnlyCallNames = strings.Fields("ABS AVG CAST CEIL CEILING COALESCE CONCAT CONCAT_WS CONVERT COUNT CURRENT_DATE CURRENT_TIMESTAMP CURDATE DATE DATE_ADD DATE_FORMAT DATE_SUB DATEDIFF DAY EXTRACT FLOOR GROUP_CONCAT HOUR IF IFNULL JSON_EXTRACT JSON_UNQUOTE LEFT LENGTH LOWER MAX MIN MONTH NOW NULLIF REPLACE RIGHT ROUND ROW_NUMBER RANK DENSE_RANK SUM TIMESTAMP TIMESTAMPDIFF TRIM UNIX_TIMESTAMP UPPER UTC_DATE UTC_TIMESTAMP YEAR")
var sqlGroups = strings.Fields("AS BY ELSE EXISTS FROM IN JOIN LATERAL NOT ON OR OVER PARTITION SELECT THEN UNION WHEN WHERE AND DISTINCT VALUES INDEX")
var blockedReadOnlyTokens = strings.Fields("ALTER ANALYZE CALL CREATE DELETE DO DROP EXECUTE GRANT HANDLER INSERT INTO LOAD LOCK OPTIMIZE PREPARE RELEASE RENAME REPAIR REVOKE SET TRUNCATE UPDATE USE FOR")

func readOnlySQL(query string) error {
	query = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(query), ";"))
	if strings.ContainsAny(query, "\\\x00") {
		return errors.New("unsupported characters in read_only SQL")
	}
	tokens := sqlToken.FindAllString(query, -1)
	if len(tokens) == 0 || !(strings.EqualFold(tokens[0], "SELECT") || strings.EqualFold(tokens[0], "WITH")) {
		return errors.New("read_only SQL must start with SELECT or WITH")
	}
	for i, token := range tokens {
		if token[0] >= 128 {
			return errors.New("unquoted non-ASCII identifier in read_only SQL")
		}
		token = strings.ToUpper(token)
		switch token {
		case ";", "@", "#", "'", "\"", "`":
			return errors.New("unsupported token in read_only SQL")
		}
		if hasSQLWord(blockedReadOnlyTokens, token) {
			return errors.New("potentially mutating statement or clause in read_only SQL")
		}
		if i+1 == len(tokens) {
			continue
		}
		next := tokens[i+1]
		if (token == "-" && next == "-") || (token == "/" && next == "*") {
			return errors.New("comments are not supported in read_only SQL")
		}
		if next == "(" && (token[0] == 96 || token[0] == '"' || token[0] == '\'' ||
			(token[0] >= 'A' && token[0] <= 'Z') || (token[0] >= '0' && token[0] <= '9') || token[0] == '_' || token[0] == '$') {
			qualified := i > 0 && tokens[i-1] == "."
			if qualified || (!hasSQLWord(readOnlyCallNames, token) && !hasSQLWord(sqlGroups, token)) {
				return errors.New("unrecognized function or clause in read_only SQL")
			}
		}
	}
	return nil
}

func hasSQLWord(words []string, token string) bool {
	for _, word := range words {
		if word == token {
			return true
		}
	}
	return false
}
