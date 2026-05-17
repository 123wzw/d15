package converter

import (
	"fmt"
	"regexp"
	"strings"
)

type QueryConverter struct{}

func NewQueryConverter() *QueryConverter {
	return &QueryConverter{}
}

type ParsedQuery struct {
	SelectClause string
	FromClause   string
	WhereClause  string
	GroupByClause string
	OrderByClause string
	LimitClause   string
}

func (qc *QueryConverter) ConvertSQLToInfluxQL(sql string, tenantID string) (string, error) {
	sql = strings.TrimSpace(sql)
	
	if !strings.HasPrefix(strings.ToUpper(sql), "SELECT") {
		return "", fmt.Errorf("only SELECT queries are supported")
	}

	parsed, err := qc.parseQuery(sql)
	if err != nil {
		return "", err
	}

	parsed.SelectClause = qc.fixNestedAggregateFunctions(parsed.SelectClause)

	whereParts := []string{}
	if parsed.WhereClause != "" {
		whereParts = append(whereParts, parsed.WhereClause)
	}
	
	if tenantID != "" {
		whereParts = append(whereParts, fmt.Sprintf(`"tenant_id" = '%s'`, tenantID))
	}

	finalWhere := ""
	if len(whereParts) > 0 {
		finalWhere = " WHERE " + strings.Join(whereParts, " AND ")
	}

	influxQL := fmt.Sprintf(
		"SELECT %s FROM %s%s",
		parsed.SelectClause,
		parsed.FromClause,
		finalWhere,
	)

	if parsed.GroupByClause != "" {
		parsed.GroupByClause = qc.fixGroupByTimeWindow(parsed.GroupByClause)
		influxQL += " GROUP BY " + parsed.GroupByClause
	}

	if parsed.OrderByClause != "" {
		influxQL += " ORDER BY " + parsed.OrderByClause
	}

	if parsed.LimitClause != "" {
		influxQL += " LIMIT " + parsed.LimitClause
	}

	return influxQL, nil
}

func (qc *QueryConverter) parseQuery(sql string) (*ParsedQuery, error) {
	result := &ParsedQuery{}

	selectRe := regexp.MustCompile(`(?i)^SELECT\s+(.+?)\s+FROM\s+`)
	selectMatch := selectRe.FindStringSubmatch(sql)
	if len(selectMatch) < 2 {
		return nil, fmt.Errorf("invalid SELECT clause")
	}
	result.SelectClause = strings.TrimSpace(selectMatch[1])

	fromIndex := strings.Index(strings.ToUpper(sql), "FROM")
	if fromIndex == -1 {
		return nil, fmt.Errorf("FROM clause not found")
	}
	remainingAfterFrom := sql[fromIndex+4:]

	clausePositions := findClausePositions(remainingAfterFrom)

	fromEnd := len(remainingAfterFrom)
	if clausePositions["where"] >= 0 && clausePositions["where"] < fromEnd {
		fromEnd = clausePositions["where"]
	}
	if clausePositions["group"] >= 0 && clausePositions["group"] < fromEnd {
		fromEnd = clausePositions["group"]
	}
	if clausePositions["order"] >= 0 && clausePositions["order"] < fromEnd {
		fromEnd = clausePositions["order"]
	}
	if clausePositions["limit"] >= 0 && clausePositions["limit"] < fromEnd {
		fromEnd = clausePositions["limit"]
	}
	result.FromClause = strings.TrimSpace(remainingAfterFrom[:fromEnd])

	if clausePositions["where"] >= 0 {
		whereStart := clausePositions["where"] + len("WHERE")
		whereEnd := len(remainingAfterFrom)
		if clausePositions["group"] >= 0 && clausePositions["group"] > whereStart {
			whereEnd = clausePositions["group"]
		}
		if clausePositions["order"] >= 0 && clausePositions["order"] > whereStart && clausePositions["order"] < whereEnd {
			whereEnd = clausePositions["order"]
		}
		if clausePositions["limit"] >= 0 && clausePositions["limit"] > whereStart && clausePositions["limit"] < whereEnd {
			whereEnd = clausePositions["limit"]
		}
		if whereStart < whereEnd {
			result.WhereClause = strings.TrimSpace(remainingAfterFrom[whereStart:whereEnd])
		}
	}

	if clausePositions["group"] >= 0 {
		groupStart := clausePositions["group"] + len("GROUP BY")
		groupEnd := len(remainingAfterFrom)
		if clausePositions["order"] >= 0 && clausePositions["order"] > groupStart {
			groupEnd = clausePositions["order"]
		}
		if clausePositions["limit"] >= 0 && clausePositions["limit"] > groupStart && clausePositions["limit"] < groupEnd {
			groupEnd = clausePositions["limit"]
		}
		if groupStart < groupEnd {
			result.GroupByClause = strings.TrimSpace(remainingAfterFrom[groupStart:groupEnd])
		}
	}

	if clausePositions["order"] >= 0 {
		orderStart := clausePositions["order"] + len("ORDER BY")
		orderEnd := len(remainingAfterFrom)
		if clausePositions["limit"] >= 0 && clausePositions["limit"] > orderStart {
			orderEnd = clausePositions["limit"]
		}
		if orderStart < orderEnd {
			result.OrderByClause = strings.TrimSpace(remainingAfterFrom[orderStart:orderEnd])
		}
	}

	if clausePositions["limit"] >= 0 {
		limitStart := clausePositions["limit"] + len("LIMIT")
		if limitStart < len(remainingAfterFrom) {
			result.LimitClause = strings.TrimSpace(remainingAfterFrom[limitStart:])
		}
	}

	return result, nil
}

func findClausePositions(s string) map[string]int {
	upper := strings.ToUpper(s)
	result := make(map[string]int)
	
	result["where"] = strings.Index(upper, "WHERE")
	result["group"] = strings.Index(upper, "GROUP BY")
	result["order"] = strings.Index(upper, "ORDER BY")
	result["limit"] = strings.Index(upper, "LIMIT")
	
	return result
}

func (qc *QueryConverter) fixNestedAggregateFunctions(selectClause string) string {
	re := regexp.MustCompile(`(?i)(count|sum|avg|mean|min|max)\s*\(\s*distinct\s*\(`)
	
	result := selectClause
	for {
		match := re.FindStringIndex(result)
		if match == nil {
			break
		}
		
		fullMatch := result[match[0]:match[1]]
		
		openParen := strings.Index(fullMatch, "(")
		outerFunc := strings.TrimSpace(fullMatch[:openParen])
		
		distinctIdx := strings.Index(strings.ToUpper(fullMatch), "DISTINCT")
		distinctStart := openParen + distinctIdx
		
		outerFuncUpper := strings.ToUpper(outerFunc)
		
		replacement := outerFuncUpper + "(DISTINCT("
		result = result[:match[0]] + replacement + result[match[0]+len(fullMatch):]
	}

	re2 := regexp.MustCompile(`(?i)\bdistinct\s*\(`)
	result = re2.ReplaceAllStringFunc(result, func(m string) string {
		return "DISTINCT("
	})

	return result
}

func (qc *QueryConverter) fixGroupByTimeWindow(groupByClause string) string {
	re := regexp.MustCompile(`(?i)time\s*\(\s*(\d+)([smhdw])\s*\)`)
	
	result := groupByClause
	result = re.ReplaceAllStringFunc(result, func(m string) string {
		submatch := re.FindStringSubmatch(m)
		if len(submatch) == 3 {
			return fmt.Sprintf("time(%s%s)", submatch[1], submatch[2])
		}
		return m
	})

	return result
}
