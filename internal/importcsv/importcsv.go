// Package importcsv parses commission source CSV exports into typed rows.
//
// It is pure (no HTTP or database dependencies): callers map the results
// back to persistence. Amounts become integer cents (int64) and no
// floating-point arithmetic is used anywhere, including intermediates.
// Both LATAM (1.234,56) and US (1,234.56) number formats are accepted.
package importcsv

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
)

// LogicalField names one mapped column in a ColumnMapping.
type LogicalField string

const (
	FieldDate          LogicalField = "date"
	FieldRepCode       LogicalField = "rep_code"
	FieldClientName    LogicalField = "client_name"
	FieldCategory      LogicalField = "category"
	FieldPaymentMethod LogicalField = "payment_method"
	FieldGrossAmount   LogicalField = "gross_amount"
	FieldStatus        LogicalField = "status"
	FieldExternalRef   LogicalField = "external_ref"
)

// AllFields lists every logical field a mapping may name, in UI order.
var AllFields = []LogicalField{
	FieldDate, FieldRepCode, FieldClientName, FieldCategory,
	FieldPaymentMethod, FieldGrossAmount, FieldStatus, FieldExternalRef,
}

// RequiredFields must be mapped for an import to be usable.
var RequiredFields = []LogicalField{FieldDate, FieldClientName, FieldGrossAmount}

// ColumnMapping maps logical fields to CSV header names.
type ColumnMapping struct {
	Date          string `json:"date"`
	RepCode       string `json:"rep_code"`
	ClientName    string `json:"client_name"`
	Category      string `json:"category"`
	PaymentMethod string `json:"payment_method"`
	GrossAmount   string `json:"gross_amount"`
	Status        string `json:"status"`
	ExternalRef   string `json:"external_ref,omitempty"`
}

// HeaderFor returns the CSV header mapped to a logical field.
func (m ColumnMapping) HeaderFor(field LogicalField) string {
	switch field {
	case FieldDate:
		return m.Date
	case FieldRepCode:
		return m.RepCode
	case FieldClientName:
		return m.ClientName
	case FieldCategory:
		return m.Category
	case FieldPaymentMethod:
		return m.PaymentMethod
	case FieldGrossAmount:
		return m.GrossAmount
	case FieldStatus:
		return m.Status
	case FieldExternalRef:
		return m.ExternalRef
	}
	return ""
}

// ValidateRequired reports the first required logical field left unmapped.
func (m ColumnMapping) ValidateRequired() error {
	for _, field := range RequiredFields {
		if strings.TrimSpace(m.HeaderFor(field)) == "" {
			return fmt.Errorf("falta mapear la columna obligatoria %q", field)
		}
	}
	return nil
}

// Exclusion operators understood by ExclusionRule.
const (
	OpEquals      = "eq"
	OpNotEquals   = "neq"
	OpContains    = "contains"
	OpNotContains = "not_contains"
)

// ExclusionRule drops a row when the raw value of Field matches Operator
// Value (case-insensitive, surrounding whitespace ignored). Rules are the
// template's row exclusion filters, for example dropping status "DEMO"
// rows or rows whose status is not "confirmed".
type ExclusionRule struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// FilterRules holds the exclusion rules saved on a template. A row is
// excluded when any rule matches it.
type FilterRules struct {
	Exclude []ExclusionRule `json:"exclude"`
}

// Validate checks every rule names a known field and operator.
func (f FilterRules) Validate() error {
	for i, rule := range f.Exclude {
		if !isLogicalField(rule.Field) {
			return fmt.Errorf("regla de exclusión %d: campo desconocido %q", i+1, rule.Field)
		}
		switch rule.Operator {
		case OpEquals, OpNotEquals, OpContains, OpNotContains:
		default:
			return fmt.Errorf("regla de exclusión %d: operador desconocido %q", i+1, rule.Operator)
		}
	}
	return nil
}

func isLogicalField(name string) bool {
	for _, field := range AllFields {
		if string(field) == name {
			return true
		}
	}
	return false
}

// matches reports whether this rule excludes a row whose logical raw
// values are given. Assumes Validate passed.
func (rule ExclusionRule) matches(raw map[LogicalField]string) bool {
	value := strings.ToLower(strings.TrimSpace(raw[LogicalField(rule.Field)]))
	target := strings.ToLower(strings.TrimSpace(rule.Value))
	switch rule.Operator {
	case OpEquals:
		return value == target
	case OpNotEquals:
		return value != target
	case OpContains:
		return strings.Contains(value, target)
	case OpNotContains:
		return !strings.Contains(value, target)
	}
	return false
}

// Excluded reports whether any exclusion rule drops the row.
func (f FilterRules) Excluded(raw map[LogicalField]string) bool {
	for _, rule := range f.Exclude {
		if rule.matches(raw) {
			return true
		}
	}
	return false
}

// ErrInvalidAmount reports an amount that cannot be read in either format.
var ErrInvalidAmount = errors.New("importcsv: invalid amount")

// ParseAmountCents converts a money string to integer cents.
//
// Both separator conventions are accepted: in LATAM format the comma
// is decimal and the dot groups thousands; in US format the dot is
// decimal and the comma groups thousands. When both separators appear,
// the rightmost one is the decimal separator. A repeated separator is
// a thousands separator
// (1.234.567, 1,234,567). With a single separator, three trailing digits
// after a non-zero integer part read as thousands (1.234 and 1,234 are
// both 1234 units); anything else reads as decimals (12,34 and 12.34 are
// 12.34 units, 0,500 is 0.5 units). Fractions beyond two digits round
// half away from zero to the nearest cent. A leading or trailing minus,
// or accounting parentheses, marks a negative amount. Currency symbols
// ($, €) and whitespace are ignored. No floating-point is used.
func ParseAmountCents(s string) (int64, error) {
	t := strings.TrimSpace(s)
	t = strings.ReplaceAll(t, "$", "")
	t = strings.ReplaceAll(t, "€", "")
	t = strings.Join(strings.Fields(t), "")

	negative := false
	if strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") && len(t) >= 2 {
		negative = true
		t = t[1 : len(t)-1]
	}
	if strings.HasPrefix(t, "-") {
		negative = true
		t = t[1:]
	} else if strings.HasPrefix(t, "+") {
		t = t[1:]
	}
	if strings.HasSuffix(t, "-") {
		negative = true
		t = strings.TrimSuffix(t, "-")
	}

	if t == "" {
		return 0, fmt.Errorf("%w: %q está vacío", ErrInvalidAmount, s)
	}
	for _, r := range t {
		if (r < '0' || r > '9') && r != '.' && r != ',' {
			return 0, fmt.Errorf("%w: %q tiene caracteres no numéricos", ErrInvalidAmount, s)
		}
	}

	intPart, fracPart, err := splitAmount(t)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, s)
	}
	if intPart == "" {
		intPart = "0"
	}
	units, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q no entra en int64", ErrInvalidAmount, s)
	}

	cents := units * 100
	switch {
	case len(fracPart) == 0:
	case len(fracPart) <= 2:
		frac, _ := strconv.ParseInt(fracPart+strings.Repeat("0", 2-len(fracPart)), 10, 64)
		cents += frac
	default:
		frac, _ := strconv.ParseInt(fracPart[:2], 10, 64)
		cents += frac
		if fracPart[2] >= '5' {
			cents++
		}
	}

	if negative {
		cents = -cents
	}
	return cents, nil
}

// splitAmount separates integer and fraction digits after resolving which
// separator (if any) is the decimal one. Returned parts are digits only.
func splitAmount(t string) (intPart, fracPart string, err error) {
	dots := strings.Count(t, ".")
	commas := strings.Count(t, ",")

	switch {
	case dots > 0 && commas > 0:
		// The rightmost separator is decimal.
		if strings.LastIndex(t, ",") > strings.LastIndex(t, ".") {
			i := strings.LastIndex(t, ",")
			return strings.ReplaceAll(t[:i], ".", ""), t[i+1:], nil
		}
		i := strings.LastIndex(t, ".")
		return strings.ReplaceAll(t[:i], ",", ""), t[i+1:], nil
	case dots+commas == 0:
		return t, "", nil
	case dots+commas > 1:
		// One repeated separator type: thousands only, integer amount.
		sep := "."
		if commas > 0 {
			sep = ","
		}
		return strings.ReplaceAll(t, sep, ""), "", nil
	default:
		var i int
		if dots == 1 {
			i = strings.Index(t, ".")
		} else {
			i = strings.Index(t, ",")
		}
		intPart, fracPart = t[:i], t[i+1:]
		if len(fracPart) == 3 && intPart != "" && intPart != "0" {
			// Ambiguous single separator with three trailing digits:
			// read as thousands (1.234, 1,234) in both conventions.
			return intPart + fracPart, "", nil
		}
		return intPart, fracPart, nil
	}
}

// ErrInvalidDate reports a date that cannot be read.
var ErrInvalidDate = errors.New("importcsv: invalid date")

var dateLayouts = []string{
	"2006-01-02",
	"2006/01/02",
	"2006.01.02",
	time.RFC3339,
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
}

// ParseDate reads a calendar date from a source export.
//
// ISO dates (2026-10-05, optionally with a time) are accepted first.
// Numeric day/month/year dates disambiguate from the values themselves:
// a part above 12 must be the day, so 25/10/2026 is day-first and
// 10/25/2026 is month-first. When both parts are 12 or below the date
// reads day-first (LATAM), matching the product's primary market.
// Two-digit years read as 20YY.
func ParseDate(s string) (date.Date, error) {
	t := strings.TrimSpace(s)
	for _, layout := range dateLayouts {
		if parsed, err := time.Parse(layout, t); err == nil {
			return date.Of(parsed), nil
		}
	}

	token := t
	if i := strings.IndexAny(token, " T"); i >= 0 {
		token = token[:i]
	}
	parts := strings.FieldsFunc(token, func(r rune) bool {
		return r == '/' || r == '-' || r == '.'
	})
	if len(parts) != 3 {
		return date.Date{}, fmt.Errorf("%w: %q no tiene formato de fecha reconocido", ErrInvalidDate, s)
	}
	nums := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return date.Date{}, fmt.Errorf("%w: %q no tiene formato de fecha reconocido", ErrInvalidDate, s)
		}
		nums[i] = n
	}
	year := nums[2]
	if year < 100 {
		year += 2000
	}
	a, b := nums[0], nums[1]
	var day, month int
	switch {
	case a > 12 && b <= 12:
		day, month = a, b
	case b > 12 && a <= 12:
		month, day = a, b
	case a <= 12 && b <= 12:
		day, month = a, b
	default:
		return date.Date{}, fmt.Errorf("%w: %q tiene día y mes mayores que 12", ErrInvalidDate, s)
	}
	calendar := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if calendar.Year() != year || int(calendar.Month()) != month || calendar.Day() != day {
		return date.Date{}, fmt.Errorf("%w: %q no es una fecha real", ErrInvalidDate, s)
	}
	return date.Of(calendar), nil
}

// ParsedRow is one validated source row, ready to persist.
type ParsedRow struct {
	// RowNumber is the 1-based line number in the file, counting the
	// header as line 1, so error messages point at the exact line.
	RowNumber     int
	OccurredOn    date.Date
	RepCode       string
	ClientName    string
	RawCategory   *string
	PaymentMethod *string
	GrossCents    int64
	ExternalRef   *string
	Status        string
}

// Result is the outcome of parsing a whole file.
type Result struct {
	Rows         []ParsedRow
	TotalRows    int // data rows seen, including excluded and malformed
	ExcludedRows int
}

// ParseError aggregates every malformed row in a file. Row numbers count
// the header as line 1.
type ParseError struct {
	Errors []string
}

func (e *ParseError) Error() string {
	shown := e.Errors
	suffix := ""
	if len(shown) > 3 {
		suffix = fmt.Sprintf(" …y %d más", len(shown)-3)
		shown = shown[:3]
	}
	return fmt.Sprintf("%d filas con errores: %s%s", len(e.Errors), strings.Join(shown, "; "), suffix)
}

// Preview reads the header and the first n data rows of a file, for the
// column-mapping screen. Rows are returned as raw trimmed strings.
func Preview(r io.Reader, n int) (headers []string, rows [][]string, err error) {
	reader, err := newCSVReader(r)
	if err != nil {
		return nil, nil, err
	}
	header, err := reader.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("no se pudo leer la fila de encabezados: %w", err)
	}
	headers = cleanCells(header)
	for len(rows) < n {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return headers, rows, fmt.Errorf("no se pudo leer el archivo: %w", err)
		}
		if isBlankRow(row) {
			continue
		}
		rows = append(rows, cleanCells(row))
	}
	return headers, rows, nil
}

// Parse reads a whole file through a mapping and exclusion filters.
//
// Exclusion rules apply to raw values before validation, so an excluded
// (for example DEMO) row never fails the import. Malformed rows are
// collected with their line numbers and returned as a *ParseError
// alongside the valid rows; callers should treat any ParseError as a
// failed import and persist nothing.
func Parse(r io.Reader, mapping ColumnMapping, filters FilterRules) (Result, error) {
	if err := mapping.ValidateRequired(); err != nil {
		return Result{}, err
	}
	if err := filters.Validate(); err != nil {
		return Result{}, err
	}

	reader, err := newCSVReader(r)
	if err != nil {
		return Result{}, err
	}
	header, err := reader.Read()
	if err != nil {
		return Result{}, fmt.Errorf("no se pudo leer la fila de encabezados: %w", err)
	}
	headers := cleanCells(header)
	index := make(map[string]int, len(headers))
	for i, name := range headers {
		if _, seen := index[name]; !seen && name != "" {
			index[name] = i
		}
	}
	for _, field := range AllFields {
		want := strings.TrimSpace(mapping.HeaderFor(field))
		if want == "" {
			continue
		}
		if _, ok := index[want]; !ok {
			return Result{}, fmt.Errorf("la columna mapeada para %q (%q) no está en el archivo; encabezados: %s",
				field, want, strings.Join(nonEmpty(headers), ", "))
		}
	}

	rawFor := func(row []string, field LogicalField) string {
		want := strings.TrimSpace(mapping.HeaderFor(field))
		if want == "" {
			return ""
		}
		i := index[want]
		if i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	maxIndex := 0
	for _, field := range AllFields {
		if want := strings.TrimSpace(mapping.HeaderFor(field)); want != "" && index[want] > maxIndex {
			maxIndex = index[want]
		}
	}

	var result Result
	var rowErrors []string
	line := 1
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			rowErrors = append(rowErrors, fmt.Sprintf("fila %d: no se pudo leer (%v)", line, err))
			continue
		}
		if isBlankRow(row) {
			continue
		}
		result.TotalRows++

		raw := make(map[LogicalField]string, len(AllFields))
		for _, field := range AllFields {
			raw[field] = rawFor(row, field)
		}
		if filters.Excluded(raw) {
			result.ExcludedRows++
			continue
		}
		if len(row) <= maxIndex {
			rowErrors = append(rowErrors, fmt.Sprintf("fila %d: faltan columnas (esperadas al menos %d, hay %d)", line, maxIndex+1, len(row)))
			continue
		}

		parsed, rowErr := buildRow(line, raw)
		if rowErr != nil {
			rowErrors = append(rowErrors, rowErr.Error())
			continue
		}
		result.Rows = append(result.Rows, parsed)
	}
	if len(rowErrors) > 0 {
		return result, &ParseError{Errors: rowErrors}
	}
	return result, nil
}

func buildRow(line int, raw map[LogicalField]string) (ParsedRow, error) {
	occurredOn, err := ParseDate(raw[FieldDate])
	if err != nil {
		return ParsedRow{}, fmt.Errorf("fila %d: fecha inválida %q", line, raw[FieldDate])
	}
	clientName := raw[FieldClientName]
	if clientName == "" {
		return ParsedRow{}, fmt.Errorf("fila %d: falta el nombre del cliente", line)
	}
	grossCents, err := ParseAmountCents(raw[FieldGrossAmount])
	if err != nil {
		return ParsedRow{}, fmt.Errorf("fila %d: monto inválido %q", line, raw[FieldGrossAmount])
	}
	return ParsedRow{
		RowNumber:     line,
		OccurredOn:    occurredOn,
		RepCode:       raw[FieldRepCode],
		ClientName:    clientName,
		RawCategory:   ptrOrNil(raw[FieldCategory]),
		PaymentMethod: ptrOrNil(raw[FieldPaymentMethod]),
		GrossCents:    grossCents,
		ExternalRef:   ptrOrNil(raw[FieldExternalRef]),
		Status:        raw[FieldStatus],
	}, nil
}

func ptrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nonEmpty(cells []string) []string {
	out := cells[:0]
	for _, cell := range cells {
		if cell != "" {
			out = append(out, cell)
		}
	}
	return out
}

func isBlankRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func cleanCells(row []string) []string {
	out := make([]string, len(row))
	for i, cell := range row {
		cell = strings.TrimSpace(strings.TrimPrefix(cell, "\ufeff"))
		out[i] = cell
	}
	return out
}

// newCSVReader builds a reader with the delimiter detected from the
// first line: LATAM spreadsheet exports commonly use ";" while US/POS
// exports use ",". Tab-separated files are accepted too.
func newCSVReader(r io.Reader) (*csv.Reader, error) {
	buffered := bufio.NewReader(r)
	firstLine, err := buffered.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("no se pudo leer el archivo: %w", err)
	}
	if strings.TrimSpace(firstLine) == "" && errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("el archivo está vacío")
	}
	delimiter := detectDelimiter(firstLine)
	reader := csv.NewReader(io.MultiReader(strings.NewReader(firstLine), buffered))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true
	return reader, nil
}

func detectDelimiter(line string) rune {
	counts := map[rune]int{',': 0, ';': 0, '\t': 0}
	inQuotes := false
	for _, r := range line {
		switch {
		case r == '"':
			inQuotes = !inQuotes
		case !inQuotes:
			if _, ok := counts[r]; ok {
				counts[r]++
			}
		}
	}
	best, bestCount := ',', -1
	for _, candidate := range []rune{',', ';', '\t'} {
		if counts[candidate] > bestCount {
			best, bestCount = candidate, counts[candidate]
		}
	}
	return best
}

// TruncateRunes caps s at n runes (for fixed-width error columns).
func TruncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	cut := 0
	for i := range s {
		if cut == n {
			return s[:i] + "…"
		}
		cut++
	}
	return s
}

// MappingFromMap converts a persisted column_map_json value to typed form.
func MappingFromMap(v map[string]any) (ColumnMapping, error) {
	var mapping ColumnMapping
	if err := decodeMap(v, &mapping); err != nil {
		return mapping, err
	}
	return mapping, nil
}

// FiltersFromMap converts a persisted filter_rules_json value to typed form.
func FiltersFromMap(v map[string]any) (FilterRules, error) {
	var filters FilterRules
	if err := decodeMap(v, &filters); err != nil {
		return filters, err
	}
	if filters.Exclude == nil {
		filters.Exclude = []ExclusionRule{}
	}
	return filters, nil
}

// MappingToMap renders a typed mapping for the JSON column.
func MappingToMap(mapping ColumnMapping) (map[string]any, error) {
	return encodeMap(mapping)
}

// FiltersToMap renders typed filter rules for the JSON column. A nil
// rule list persists as an explicit empty list.
func FiltersToMap(filters FilterRules) (map[string]any, error) {
	if filters.Exclude == nil {
		filters.Exclude = []ExclusionRule{}
	}
	return encodeMap(filters)
}

func decodeMap(v map[string]any, into any) error {
	if v == nil {
		return nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

func encodeMap(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}
