package postgresql

import (
	"encoding/json"

	nodes "github.com/sqlc-dev/oliphant"
)

// Fingerprint reduces a query to its whole parse tree, without positions, so
// it survives changes in whitespace, case and layout and nothing else. sqlc
// fmt uses it to prove a formatted statement still parses to the same query.
//
// It isn't pg_query's fingerprint, which groups similar queries: that one
// leaves out constants, aliases and other fields.
func (p *Parser) Fingerprint(sql string) (string, error) {
	tree, err := nodes.ParseToJSON(sql)
	if err != nil {
		return "", normalizeErr(err)
	}
	var v any
	if err := json.Unmarshal([]byte(tree), &v); err != nil {
		return "", err
	}
	dropPositions(v)
	out, err := json.Marshal(v)
	return string(out), err
}

func dropPositions(v any) {
	switch v := v.(type) {
	case []any:
		for _, item := range v {
			dropPositions(item)
		}
	case map[string]any:
		for key, item := range v {
			switch key {
			case "location", "arg_location", "name_location", "payload_location",
				"conninfo_location", "stmt_location", "stmt_len",
				"list_start", "list_end", "rexpr_list_start", "rexpr_list_end":
				delete(v, key)
			default:
				dropPositions(item)
			}
		}
	}
}
