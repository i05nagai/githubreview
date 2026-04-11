package checkstyle

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<checkstyle version="8.0">
  <file name="/home/ci/repo/src/main.go">
    <error line="10" column="1" severity="error" message="Missing godoc" source="com.check.GoDoc"/>
    <error line="20" column="5" severity="warning" message="Line too long" source="com.check.LineLength"/>
  </file>
  <file name="/home/ci/repo/src/util.go">
    <error line="5" column="1" severity="info" message="Unused import" source="com.check.Import"/>
  </file>
</checkstyle>`

	violations, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(violations) != 3 {
		t.Fatalf("Parse() returned %d violations, want 3", len(violations))
	}

	tests := []struct {
		file     string
		line     int
		column   int
		severity string
		message  string
		source   string
	}{
		{"/home/ci/repo/src/main.go", 10, 1, "error", "Missing godoc", "com.check.GoDoc"},
		{"/home/ci/repo/src/main.go", 20, 5, "warning", "Line too long", "com.check.LineLength"},
		{"/home/ci/repo/src/util.go", 5, 1, "info", "Unused import", "com.check.Import"},
	}

	for i, tt := range tests {
		v := violations[i]
		if v.File != tt.file || v.Line != tt.line || v.Column != tt.column ||
			v.Severity != tt.severity || v.Message != tt.message || v.Source != tt.source {
			t.Errorf("violations[%d] = %+v, want %+v", i, v, tt)
		}
	}
}

func TestParseEmpty(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?><checkstyle version="8.0"></checkstyle>`
	violations, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("Parse() returned %d violations, want 0", len(violations))
	}
}

func TestParseInvalidXML(t *testing.T) {
	_, err := Parse(strings.NewReader("not xml"))
	if err == nil {
		t.Error("Parse() expected error for invalid XML, got nil")
	}
}
