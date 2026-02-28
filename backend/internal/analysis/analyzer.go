package analysis

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type Finding struct {
	LineNumber int
	Severity   string
	Message    string
	RuleName   string
}

func AnalyzeCode(code string, language string) []Finding {
	lines := strings.Split(code, "\n")
	var findings []Finding

	for i, line := range lines {
		lineNum := i + 1

		// Rule: Line too long (>120 chars)
		if utf8.RuneCountInString(line) > 120 {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "warning",
				Message:    fmt.Sprintf("Line exceeds 120 characters (%d chars)", utf8.RuneCountInString(line)),
				RuleName:   "line-length",
			})
		}

		trimmed := strings.TrimSpace(line)

		// Rule: TODO/FIXME detection
		upperLine := strings.ToUpper(trimmed)
		if strings.Contains(upperLine, "TODO") {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "info",
				Message:    "TODO comment found — consider resolving before merge",
				RuleName:   "todo-comment",
			})
		}
		if strings.Contains(upperLine, "FIXME") {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "warning",
				Message:    "FIXME comment found — this should be addressed",
				RuleName:   "fixme-comment",
			})
		}
		if strings.Contains(upperLine, "HACK") {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "warning",
				Message:    "HACK comment found — consider refactoring",
				RuleName:   "hack-comment",
			})
		}

		// Rule: Console/debug statements
		if containsDebugStatement(trimmed, language) {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "warning",
				Message:    "Debug/console statement detected — remove before production",
				RuleName:   "no-debug",
			})
		}

		// Rule: Trailing whitespace
		if len(line) > 0 && (line[len(line)-1] == ' ' || line[len(line)-1] == '\t') {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "info",
				Message:    "Trailing whitespace detected",
				RuleName:   "no-trailing-whitespace",
			})
		}

		// Rule: Empty catch/except blocks
		if isEmptyCatchBlock(trimmed, language) {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "error",
				Message:    "Empty error handling block — errors should not be silently ignored",
				RuleName:   "no-empty-catch",
			})
		}

		// Rule: Hardcoded credentials pattern
		if containsHardcodedSecret(trimmed) {
			findings = append(findings, Finding{
				LineNumber: lineNum,
				Severity:   "error",
				Message:    "Possible hardcoded credential detected — use environment variables",
				RuleName:   "no-hardcoded-secrets",
			})
		}
	}

	// Rule: File too long
	if len(lines) > 500 {
		findings = append(findings, Finding{
			LineNumber: 1,
			Severity:   "warning",
			Message:    fmt.Sprintf("File has %d lines — consider splitting into smaller modules", len(lines)),
			RuleName:   "file-length",
		})
	}

	// Rule: No newline at end of file
	if len(code) > 0 && code[len(code)-1] != '\n' {
		findings = append(findings, Finding{
			LineNumber: len(lines),
			Severity:   "info",
			Message:    "File should end with a newline character",
			RuleName:   "final-newline",
		})
	}

	return findings
}

func containsDebugStatement(line, lang string) bool {
	lower := strings.ToLower(line)
	switch lang {
	case "javascript", "typescript", "js", "ts":
		return strings.Contains(lower, "console.log") || strings.Contains(lower, "console.debug")
	case "python", "py":
		return strings.HasPrefix(lower, "print(") || strings.Contains(lower, "pdb.set_trace")
	case "go", "golang":
		return strings.Contains(lower, "fmt.println") && strings.Contains(lower, "debug")
	case "java":
		return strings.Contains(lower, "system.out.println")
	default:
		return false
	}
}

func isEmptyCatchBlock(line, lang string) bool {
	lower := strings.ToLower(line)
	switch lang {
	case "javascript", "typescript", "js", "ts", "java":
		return lower == "catch {}" || lower == "catch(e) {}" || lower == "catch (e) {}"
	case "python", "py":
		return lower == "except:" || lower == "except Exception:" || strings.HasPrefix(lower, "except") && strings.HasSuffix(lower, "pass")
	default:
		return false
	}
}

func containsHardcodedSecret(line string) bool {
	lower := strings.ToLower(line)
	patterns := []string{"password =", "password=", "api_key =", "api_key=", "secret =", "secret=", "apikey =", "apikey="}
	for _, p := range patterns {
		if strings.Contains(lower, p) && (strings.Contains(line, "\"") || strings.Contains(line, "'")) {
			return true
		}
	}
	return false
}
