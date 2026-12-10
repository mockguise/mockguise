package response

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/mockguise/mockguise/internal/core"
)

const maxSeqLength = 10000

var (
	errInvalidRandomRange = errors.New("randomInt: minVal must be <= maxVal")
	errNegativeSeqCount   = errors.New("seq: count must be non-negative")
	errInvalidSeqRange    = errors.New("seq: end must be >= start")
	errSeqLimitExceeded   = errors.New("seq: length exceeds maximum of 10000")
	errInvalidSeqArity    = errors.New("seq: expected 1 or 2 arguments")
)

func buildFuncMap(req core.IncomingRequest, segments []string) template.FuncMap {
	return template.FuncMap{
		"pathSegment": func(idx int) string {
			if idx < 0 || idx >= len(segments) {
				return ""
			}
			return segments[idx]
		},
		"query": func(name string) string {
			if vals := req.Query[name]; len(vals) > 0 {
				return vals[0]
			}
			return ""
		},
		"queryAll": func(name string) []string {
			return slices.Clone(req.Query[name])
		},
		"queryInt": func(name string, defaultVal int) int {
			vals := req.Query[name]
			if len(vals) == 0 {
				return defaultVal
			}
			parsed, err := strconv.Atoi(vals[0])
			if err != nil {
				return defaultVal
			}
			return parsed
		},
		"header": func(name string) string {
			vals, ok := req.HeaderValues(name)
			if !ok || len(vals) == 0 {
				return ""
			}
			return vals[0]
		},
		"jsonPath":  resolveJSONPath,
		"uuid":      generateUUID,
		"now":       formatNow,
		"randomInt": randomInt,
		"seq":       generateSeq,
		"add":       addInts,
		"sub":       subInts,
		"mul":       mulInts,
		"default":   defaultValue,
		"lower":     strings.ToLower,
		"upper":     strings.ToUpper,
	}
}

func resolveJSONPath(body, path string) any {
	if strings.TrimSpace(body) == "" {
		return ""
	}

	var current any
	if err := json.Unmarshal([]byte(body), &current); err != nil {
		return ""
	}

	cleanPath := strings.TrimPrefix(path, "$.")
	cleanPath = strings.TrimPrefix(cleanPath, "$")
	if cleanPath == "" {
		if current == nil {
			return ""
		}
		return current
	}

	for _, seg := range strings.Split(cleanPath, ".") {
		next, ok := stepJSONSegment(current, seg)
		if !ok {
			return ""
		}
		current = next
	}

	if current == nil {
		return ""
	}
	return current
}

func stepJSONSegment(current any, seg string) (any, bool) {
	switch typed := current.(type) {
	case map[string]any:
		val, ok := typed[seg]
		return val, ok
	case []any:
		idx, err := strconv.Atoi(seg)
		if err != nil || idx < 0 || idx >= len(typed) {
			return nil, false
		}
		return typed[idx], true
	default:
		return nil, false
	}
}

func generateUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func formatNow(layout ...string) string {
	t := time.Now().UTC()
	if len(layout) == 0 || layout[0] == "" {
		return t.Format(time.RFC3339)
	}
	switch layout[0] {
	case "unix":
		return strconv.FormatInt(t.Unix(), 10)
	case "unixMilli":
		return strconv.FormatInt(t.UnixMilli(), 10)
	default:
		return t.Format(layout[0])
	}
}

func randomInt(minVal, maxVal int) (int, error) {
	if minVal > maxVal {
		return 0, errInvalidRandomRange
	}
	if minVal == maxVal {
		return minVal, nil
	}
	span := new(big.Int).Sub(big.NewInt(int64(maxVal)), big.NewInt(int64(minVal)))
	span.Add(span, big.NewInt(1))
	n, err := rand.Int(rand.Reader, span)
	if err != nil {
		return 0, fmt.Errorf("randomInt: %w", err)
	}
	return minVal + int(n.Int64()), nil
}

func generateSeq(args ...int) ([]int, error) {
	var start, count int
	switch len(args) {
	case 1:
		if args[0] < 0 {
			return nil, errNegativeSeqCount
		}
		start = 0
		count = args[0]
	case 2:
		if args[1] < args[0] {
			return nil, errInvalidSeqRange
		}
		start = args[0]
		count = args[1] - args[0] + 1
	default:
		return nil, errInvalidSeqArity
	}

	if count > maxSeqLength {
		return nil, errSeqLimitExceeded
	}

	out := make([]int, count)
	for i := range count {
		out[i] = start + i
	}
	return out, nil
}

func addInts(nums ...int) int {
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum
}

func subInts(a, b int) int {
	return a - b
}

func mulInts(nums ...int) int {
	if len(nums) == 0 {
		return 0
	}
	prod := 1
	for _, n := range nums {
		prod *= n
	}
	return prod
}

func defaultValue(fallback, val any) any {
	if val == nil {
		return fallback
	}
	switch v := val.(type) {
	case string:
		if v == "" {
			return fallback
		}
	case int:
		if v == 0 {
			return fallback
		}
	case int64:
		if v == 0 {
			return fallback
		}
	case float64:
		if v == 0 {
			return fallback
		}
	}
	return val
}
